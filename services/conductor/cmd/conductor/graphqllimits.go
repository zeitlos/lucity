package main

import (
	"context"

	gqlgen "github.com/99designs/gqlgen/graphql"
	"github.com/vektah/gqlparser/v2/ast"
	"github.com/vektah/gqlparser/v2/gqlerror"
	"github.com/vektah/gqlparser/v2/parser"
)

type documentLimits struct {
	cache gqlgen.Cache[*ast.QueryDocument]
}

var (
	_ gqlgen.HandlerExtension          = documentLimits{}
	_ gqlgen.OperationParameterMutator = documentLimits{}
)

func (documentLimits) ExtensionName() string {
	return "DocumentLimits"
}

func (documentLimits) Validate(gqlgen.ExecutableSchema) error {
	return nil
}

func (l documentLimits) MutateOperationParameters(ctx context.Context, params *gqlgen.RawParams) *gqlerror.Error {
	if len(params.Query) > maxGraphQLQueryBytes {
		return gqlerror.Errorf("the query is larger than %d KiB", maxGraphQLQueryBytes>>10)
	}

	if _, ok := l.cache.Get(ctx, params.Query); ok {
		return nil
	}

	doc, err := parser.ParseQueryWithTokenLimit(&ast.Source{Input: params.Query}, maxGraphQLTokens)

	if err != nil {
		return nil
	}

	if len(doc.Operations) > 1 {
		return gqlerror.Errorf("send one operation per request")
	}

	if name, ok := repeatedResponseName(doc); ok {
		return gqlerror.Errorf("the field %q is selected more than %d times in one selection", name, maxResponseNameRepeats)
	}

	return nil
}

func repeatedResponseName(doc *ast.QueryDocument) (string, bool) {
	var sets []ast.SelectionSet

	for _, operation := range doc.Operations {
		sets = appendSelectionSets(sets, operation.SelectionSet)
	}

	for _, fragment := range doc.Fragments {
		sets = appendSelectionSets(sets, fragment.SelectionSet)
	}

	for _, set := range sets {
		counts := map[string]int{}

		countResponseNames(doc, set, counts, map[string]bool{})

		for name, count := range counts {
			if count > maxResponseNameRepeats {
				return name, true
			}
		}
	}

	return "", false
}

func appendSelectionSets(sets []ast.SelectionSet, set ast.SelectionSet) []ast.SelectionSet {
	if len(set) == 0 {
		return sets
	}

	sets = append(sets, set)

	for _, selection := range set {
		switch selection := selection.(type) {
		case *ast.Field:
			sets = appendSelectionSets(sets, selection.SelectionSet)
		case *ast.InlineFragment:
			sets = appendSelectionSets(sets, selection.SelectionSet)
		}
	}

	return sets
}

func countResponseNames(doc *ast.QueryDocument, set ast.SelectionSet, counts map[string]int, spread map[string]bool) {
	for _, selection := range set {
		switch selection := selection.(type) {
		case *ast.Field:
			name := selection.Alias

			if name == "" {
				name = selection.Name
			}

			counts[name]++
		case *ast.InlineFragment:
			countResponseNames(doc, selection.SelectionSet, counts, spread)
		case *ast.FragmentSpread:
			if spread[selection.Name] {
				continue
			}

			spread[selection.Name] = true

			if fragment := doc.Fragments.ForName(selection.Name); fragment != nil {
				countResponseNames(doc, fragment.SelectionSet, counts, spread)
			}
		}
	}
}
