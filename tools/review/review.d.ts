export interface ReviewOptions {
  project?: string;
  folder?: string;
  source?: (element: Element) => string | undefined;
}

export interface Review {
  prompt: () => string;
  open: () => void;
}

export function mountReview(options?: ReviewOptions): Review;
