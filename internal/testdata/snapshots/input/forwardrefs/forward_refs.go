package forwardrefs

// E is unrelated to the type parameters called E below.
type E struct{}

func Last[S ~[]E, E any](s S) E { return s[len(s)-1] }

func Keys[M ~map[K]V, K comparable, V any](m M) []K { return nil }

type Stack[S ~[]T, T any] struct{ items S }

func retry(attempts int) {
	for range attempts {
		if attempts > 3 {
			goto done
		}
	}
done:
}
