package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/netip"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/zeitlos/lucity/pkg/logto"
	"github.com/zeitlos/lucity/pkg/oidc"
	"github.com/zeitlos/lucity/pkg/platform"
	"github.com/zeitlos/lucity/pkg/session"
	"github.com/zeitlos/lucity/pkg/usererror"
	gatewaygraphql "github.com/zeitlos/lucity/services/conductor/internal/api/graphql"
	"github.com/zeitlos/lucity/services/conductor/internal/api/graphql/directive"
	"github.com/zeitlos/lucity/services/conductor/internal/api/graphql/model"
	"github.com/zeitlos/lucity/services/conductor/internal/conductor"

	"github.com/zeitlos/lucity/pkg/auth"
	"github.com/zeitlos/lucity/pkg/tenant"

	"github.com/99designs/gqlgen/graphql"
	gqlgen "github.com/99designs/gqlgen/graphql"
	gqlhandler "github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/coder/websocket"
	"github.com/rs/cors"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

type GraphQLServer struct {
	server *http.Server
	port   string
}

const (
	hasRoleDirective        = "hasRole"
	allowSuspendedDirective = "allowSuspended"
)

const (
	maxSubscriptionsPerConnection = 20
	maxGraphQLTokens              = 2000
	maxGraphQLBodyBytes           = 1 << 20
	maxGraphQLQueryBytes          = 64 << 10
	maxResponseNameRepeats        = 20
	exclusiveComplexity           = 300
)

type openSubscriptionsKey struct{}

func NewGraphQLServer(port string, conductorClient *conductor.Client, oidcProvider *oidc.Provider, tokens *sessionTokens, codec *session.Codec, verifier *auth.Verifier, logtoClient *logto.Client, callbackURL, dashboardURL, githubAppSlug, githubActionsAudience, oidcIssuer, oidcAudience, oidcCLIClientID string) *GraphQLServer {
	resolver := gatewaygraphql.Resolver{
		Conductor: conductorClient,
	}

	constraintDir := directive.New()

	var complexity gatewaygraphql.ComplexityRoot

	detectServicesCost := func(int, string, *string) int {
		return exclusiveComplexity
	}

	complexity.Query.DetectServices = detectServicesCost
	complexity.Mutation.DetectServices = detectServicesCost
	complexity.Mutation.ExecuteQuery = func(int, platform.DatabaseID, string) int {
		return exclusiveComplexity
	}
	complexity.Query.DatabaseTableData = func(int, platform.DatabaseID, string, *string, *int, *int) int {
		return exclusiveComplexity
	}

	srv := gqlhandler.New(gatewaygraphql.NewExecutableSchema(gatewaygraphql.Config{
		Resolvers:  &resolver,
		Complexity: complexity,
		Directives: gatewaygraphql.DirectiveRoot{
			Constraint: constraintDir.Validate,
			AllowSuspended: func(ctx context.Context, obj interface{}, next gqlgen.Resolver) (interface{}, error) {
				return next(ctx)
			},
			HasRole: func(ctx context.Context, obj interface{}, next gqlgen.Resolver, required model.Role) (interface{}, error) {
				if required == model.RoleAnonymous {
					return next(ctx)
				}

				claims, err := auth.FromContext(ctx)

				if err != nil {
					return nil, usererror.New("unauthenticated")
				}

				if required == model.RoleAuthenticated {
					return next(ctx)
				}

				converted, err := convertRole(required)

				if err != nil {
					return nil, err
				}

				workspace, err := tenant.FromContext(ctx)

				if err != nil {
					return nil, usererror.New("workspace not specified")
				}

				if !claims.WorkspaceRoleIn(workspace).Satisfies(converted) {
					return nil, usererror.New("forbidden: insufficient role")
				}

				oc := gqlgen.GetOperationContext(ctx)

				// Check workspace suspension for mutations (queries are never blocked).
				if oc.Operation == nil || oc.Operation.Operation != ast.Mutation {
					return next(ctx)
				}

				fc := gqlgen.GetFieldContext(ctx)
				allowSuspended := false

				if fc != nil && fc.Field.Definition != nil {
					for _, d := range fc.Field.Definition.Directives {
						if d.Name == allowSuspendedDirective {
							// Skip if the field is marked @allowSuspended (checked via AST, not directive order).
							allowSuspended = true
							break
						}
					}
				}

				if !allowSuspended {
					org, err := logtoClient.OrganizationByName(ctx, workspace)

					if err != nil {
						return nil, err
					}

					suspended := false

					if raw, exists := org.CustomData["suspended"]; exists {
						if v, ok := raw.(bool); ok {
							suspended = v
						} else {
							// key is present but value malformed
							suspended = true
						}
					}

					if suspended {
						slog.Warn("mutation blocked: workspace suspended", "workspace", workspace, "operation", oc.OperationName)

						if abuse, _ := org.CustomData["abuse"].(bool); abuse {
							return nil, usererror.Errorf("this workspace is suspended; choose a paid plan at %s/%s/~/billing to continue", dashboardURL, workspace)
						}

						return nil, usererror.Errorf("this workspace is suspended because of a payment issue; add or update a payment method at %s/%s/~/billing to continue", dashboardURL, workspace)
					}
				}

				return next(ctx)
			},
		},
	}))

	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.POST{})

	originPatterns := []string{"localhost:5173"}
	if u, err := url.Parse(dashboardURL); err == nil && u.Host != "" {
		originPatterns = append(originPatterns, u.Host)
	}

	srv.AddTransport(transport.Websocket{
		KeepAlivePingInterval: 10 * time.Second,
		PingPongInterval:      15 * time.Second,
		Implementation: transport.CoderWebsocketImplementation{
			AcceptOptions: websocket.AcceptOptions{
				OriginPatterns: originPatterns,
			},
		},
		InitFunc: func(ctx context.Context, initPayload transport.InitPayload) (context.Context, *transport.InitPayload, error) {
			// Non-browser clients authenticate with a bearer token in
			// connectionParams. Browser clients arrive with their session
			// cookie already resolved to claims on the HTTP upgrade request.
			var expiresAt time.Time

			if claims, err := auth.FromContext(ctx); err == nil {
				expiresAt = claims.ExpiresAt
			}

			token, _ := initPayload["Authorization"].(string)
			if token != "" {
				token = strings.TrimPrefix(token, "Bearer ")
				if claims, err := verifier.ValidateToken(ctx, token); err == nil {
					ctx = auth.NewContext(ctx, claims)
					ctx = auth.WithToken(ctx, token)
					expiresAt = claims.ExpiresAt
				}
			}

			// Workspace: browser can't send custom headers on WS upgrade,
			// so read from connectionParams.
			if ws, ok := initPayload[tenant.Header].(string); ok && ws != "" {
				ctx = tenant.NewContext(ctx, ws)

				// Cookie clients have no per-workspace token yet; mint it
				// from the session and fold the role into the claims.
				if data, ok := sessionFromContext(ctx); ok {
					if orgToken, err := tokens.workspaceToken(ctx, data, ws); err == nil {
						if tokenClaims, err := verifier.ValidateToken(ctx, orgToken); err == nil {
							if claims, err := auth.FromContext(ctx); err == nil {
								claims.Workspaces = tokenClaims.Workspaces
								ctx = auth.NewContext(ctx, claims)
								expiresAt = tokenClaims.ExpiresAt
							}
						}
					}
				}
			}

			if expiresAt.IsZero() {
				return ctx, nil, usererror.New("unauthenticated")
			}

			ctx = context.WithValue(ctx, openSubscriptionsKey{}, &atomic.Int32{})

			var cancel context.CancelFunc
			ctx, cancel = context.WithDeadline(ctx, expiresAt)
			context.AfterFunc(ctx, cancel)

			return ctx, &initPayload, nil
		},
		InitTimeout: 10 * time.Second,
	})
	queryCache := lru.New[*ast.QueryDocument](1000)

	srv.SetQueryCache(queryCache)
	srv.SetParserTokenLimit(maxGraphQLTokens)
	srv.Use(documentLimits{cache: queryCache})
	srv.Use(extension.Introspection{})
	srv.Use(extension.FixedComplexityLimit(exclusiveComplexity))

	// Audit logging for mutations
	srv.AroundOperations(func(ctx context.Context, next gqlgen.OperationHandler) gqlgen.ResponseHandler {
		oc := gqlgen.GetOperationContext(ctx)

		if oc.Operation == nil || oc.Operation.Operation != ast.Mutation {
			return next(ctx)
		}

		slog.InfoContext(ctx, "graphql mutation", "operation", oc.OperationName)

		return next(ctx)
	})

	srv.AroundOperations(func(ctx context.Context, next gqlgen.OperationHandler) gqlgen.ResponseHandler {
		oc := gqlgen.GetOperationContext(ctx)
		open, ok := ctx.Value(openSubscriptionsKey{}).(*atomic.Int32)

		if oc.Operation == nil || oc.Operation.Operation != ast.Subscription || !ok {
			return next(ctx)
		}

		if open.Add(1) > maxSubscriptionsPerConnection {
			open.Add(-1)

			return gqlgen.OneShot(gqlgen.ErrorResponse(ctx, "too many subscriptions on this connection"))
		}

		responses := next(ctx)

		return func(ctx context.Context) *gqlgen.Response {
			response := responses(ctx)

			if response == nil {
				open.Add(-1)
			}

			return response
		}
	})

	// Enforcing IDs stay within workspace provided by header.
	srv.AroundFields(func(ctx context.Context, next graphql.Resolver) (any, error) {
		fc := graphql.GetFieldContext(ctx)

		for _, arg := range fc.Args {
			err := walkWorkspaceScoped(reflect.ValueOf(arg), func(scoped platform.WorkspaceScoped) error {
				callerWorkspace, err := tenant.FromContext(ctx)

				if err != nil {
					if _, err := auth.FromContext(ctx); err != nil {
						return usererror.New("unauthenticated")
					}

					return usererror.New("workspace not specified")
				}

				if scoped.WorkspaceID() != callerWorkspace {
					slog.WarnContext(ctx, "workspaces of id and header don't match", "id", scoped.WorkspaceID(), "header", callerWorkspace)

					return usererror.New("not found")
				}

				namespaced, ok := scoped.(interface{ Namespace() string })

				if !ok {
					return nil
				}

				allowed, err := conductorClient.NamespaceAllowed(ctx, namespaced.Namespace(), callerWorkspace)

				if err != nil {
					return err
				}

				if !allowed {
					slog.WarnContext(ctx, "namespace of id belongs to another workspace", "namespace", namespaced.Namespace(), "header", callerWorkspace)

					return usererror.New("not found")
				}

				return nil
			})

			if err != nil {
				return nil, err
			}
		}

		return next(ctx)
	})

	srv.SetErrorPresenter(func(ctx context.Context, err error) *gqlerror.Error {
		var dbProv *conductor.DatabaseProvisioningError
		if errors.As(err, &dbProv) {
			return &gqlerror.Error{
				Message:    "Database is provisioning",
				Extensions: map[string]interface{}{"code": "DATABASE_PROVISIONING"},
			}
		}

		presented := gqlgen.DefaultErrorPresenter(ctx, err)

		if presented.Err == nil {
			return presented
		}

		if gate, ok := conductor.AsGateError(err); ok {
			extensions := map[string]interface{}{"code": string(gate.Availability)}

			if gate.Plan.Paid() {
				extensions["plan"] = strings.ToUpper(string(gate.Plan))
			}

			return &gqlerror.Error{Message: gate.Message, Path: presented.Path, Locations: presented.Locations, Extensions: extensions}
		}

		if errors.Is(err, conductor.ErrPrepaidCard) {
			return &gqlerror.Error{
				Message:    "That card is prepaid. Use a debit or credit card, or choose a plan, which accepts prepaid cards. Nothing was charged.",
				Path:       presented.Path,
				Locations:  presented.Locations,
				Extensions: map[string]interface{}{"code": "PREPAID_CARD"},
			}
		}

		var userErr *usererror.Error
		if errors.As(err, &userErr) {
			return &gqlerror.Error{Message: userErr.Error(), Path: presented.Path, Locations: presented.Locations}
		}

		slog.ErrorContext(ctx, "error during graphql operation", "path", presented.Path.String(), "error", err)

		return &gqlerror.Error{Message: "an unexpected error occurred", Path: presented.Path, Locations: presented.Locations}
	})

	srv.AroundRootFields(func(ctx context.Context, next graphql.RootResolver) graphql.Marshaler {
		rc := graphql.GetRootFieldContext(ctx)

		if rc == nil {
			return next(ctx)
		}

		if strings.HasPrefix(rc.Field.Name, "__") {
			return next(ctx)
		}

		def := rc.Field.Definition

		if def == nil || def.Directives.ForName(hasRoleDirective) == nil {
			slog.ErrorContext(ctx, "root field has no auth directive", "type", rc.Object, "field", rc.Field.Name)

			graphql.AddError(ctx, gqlerror.Errorf("%s.%s has no auth directive", rc.Object, rc.Field.Name))

			return graphql.Null
		}

		return next(ctx)
	})

	mux := http.NewServeMux()

	// Health endpoints
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"UP"}`))
	})
	mux.HandleFunc("/health/live", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("/health/ready", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// Auth endpoints
	var ciVerifier *githubActionsVerifier
	if githubActionsAudience != "" {
		ciVerifier = newGitHubActionsVerifier(githubActionsAudience)
	}
	registerAuthRoutes(mux, oidcProvider, tokens, codec, conductorClient, logtoClient, callbackURL, dashboardURL, githubAppSlug, oidcIssuer, oidcAudience, oidcCLIClientID, ciVerifier)

	// GraphQL endpoints
	mux.Handle("/playground", playground.Handler("GraphQL playground", "/graphql"))
	mux.Handle("/graphql", requireAuthentication(http.MaxBytesHandler(srv, maxGraphQLBodyBytes)))

	authMiddleware := sessionAuth(tokens, codec, verifier)

	// TODO: Validate if CORS is even needed. Dashboard and conductor run under the same hostname.
	corsHandler := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", dashboardURL},
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization", "X-Lucity-Account-Token", tenant.Header},
		AllowCredentials: true,
	})

	handler := rateLimitMiddleware(
		corsHandler.Handler(
			securityHeadersMiddleware(
				clientAddressMiddleware(
					authMiddleware(
						tenant.Middleware(
							tenant.AuthorizeMiddleware(mux),
						),
					),
				),
			),
		),
	)

	return &GraphQLServer{
		port: port,
		server: &http.Server{
			Addr:         ":" + port,
			Handler:      handler,
			ReadTimeout:  30 * time.Second,
			WriteTimeout: 60 * time.Second,
			IdleTimeout:  120 * time.Second,
		},
	}
}

func walkWorkspaceScoped(v reflect.Value, visit func(platform.WorkspaceScoped) error) error {
	if !v.IsValid() || !v.CanInterface() {
		return nil
	}

	if (v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface) && v.IsNil() {
		return nil
	}

	if scoped, ok := v.Interface().(platform.WorkspaceScoped); ok {
		return visit(scoped)
	}

	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		return walkWorkspaceScoped(v.Elem(), visit)
	case reflect.Struct:
		for i := range v.NumField() {
			if v.Type().Field(i).PkgPath != "" {
				continue
			}

			if err := walkWorkspaceScoped(v.Field(i), visit); err != nil {
				return err
			}
		}
	case reflect.Slice, reflect.Array:
		for i := range v.Len() {
			if err := walkWorkspaceScoped(v.Index(i), visit); err != nil {
				return err
			}
		}
	}

	return nil
}

func (s *GraphQLServer) Start() error {
	slog.Info("graphql playground enabled", "url", fmt.Sprintf("http://localhost:%s/playground", s.port))
	return s.server.ListenAndServe()
}

func (s *GraphQLServer) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}

func (s *GraphQLServer) Label() string {
	return "GraphQL"
}

func requireAuthentication(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		websocketUpgrade := r.Method == http.MethodGet && strings.EqualFold(r.Header.Get("Upgrade"), "websocket")

		if r.Method == http.MethodOptions || websocketUpgrade {
			next.ServeHTTP(w, r)
			return
		}

		if _, err := auth.FromContext(r.Context()); err != nil {
			writeGraphQLError(w, http.StatusUnauthorized, "unauthenticated")
			return
		}

		next.ServeHTTP(w, r)
	})
}

// securityHeadersMiddleware adds standard security headers to all responses.
func securityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains")
		next.ServeHTTP(w, r)
	})
}

// clientAddressMiddleware records the address a request reached the platform
// from: the rightmost X-Forwarded-For entry, which the gateway appends.
func clientAddressMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if address, ok := gatewayClientAddress(r); ok {
			r = r.WithContext(conductor.WithClientAddress(r.Context(), address))
		}

		next.ServeHTTP(w, r)
	})
}

func gatewayClientAddress(r *http.Request) (netip.Addr, bool) {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		entries := strings.Split(forwarded, ",")

		if address, err := netip.ParseAddr(strings.TrimSpace(entries[len(entries)-1])); err == nil {
			return address, true
		}
	}

	if addressPort, err := netip.ParseAddrPort(r.RemoteAddr); err == nil {
		return addressPort.Addr(), true
	}

	return netip.Addr{}, false
}

// rateLimitMiddleware implements a simple per-IP token bucket rate limiter.
// Each IP gets 100 requests per second with a burst of 200.
func rateLimitMiddleware(next http.Handler) http.Handler {
	type bucket struct {
		tokens   float64
		lastSeen time.Time
	}

	var (
		mu      sync.Mutex
		clients = make(map[string]*bucket)
	)

	const (
		rate      = 100.0 // tokens per second
		burstSize = 200.0
	)

	// Clean up stale entries periodically
	go func() {
		for {
			time.Sleep(5 * time.Minute)
			mu.Lock()
			for ip, b := range clients {
				if time.Since(b.lastSeen) > 10*time.Minute {
					delete(clients, ip)
				}
			}
			mu.Unlock()
		}
	}()

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/health") {
			next.ServeHTTP(w, r)
			return
		}

		ip := r.RemoteAddr
		if address, ok := gatewayClientAddress(r); ok {
			ip = address.String()
		}

		mu.Lock()
		b, exists := clients[ip]
		now := time.Now()
		if !exists {
			b = &bucket{tokens: burstSize, lastSeen: now}
			clients[ip] = b
		}

		// Refill tokens based on elapsed time
		elapsed := now.Sub(b.lastSeen).Seconds()
		b.tokens += elapsed * rate
		if b.tokens > burstSize {
			b.tokens = burstSize
		}
		b.lastSeen = now

		if b.tokens < 1 {
			mu.Unlock()
			w.Header().Set("Retry-After", "1")
			http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
			return
		}

		b.tokens--
		mu.Unlock()

		next.ServeHTTP(w, r)
	})
}

func convertRole(role model.Role) (auth.WorkspaceRole, error) {
	switch role {
	case model.RoleWorkspaceAdmin:
		return auth.WorkspaceRoleAdmin, nil
	case model.RoleWorkspaceMember:
		return auth.WorkspaceRoleUser, nil
	case model.RoleWorkspaceDeployer:
		return auth.WorkspaceRoleDeployer, nil
	}

	return "", fmt.Errorf("unknown role: %q", role)
}
