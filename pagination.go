package gerrit

// ListOptions carries the pagination/query parameters shared by Gerrit's
// list endpoints.
type ListOptions struct {
	// Limit caps the number of results per page (the n= parameter). 0 uses the
	// server default.
	Limit int
	// Start is the offset into the result set (the S= parameter).
	Start int
	// NoLimit removes the server's default result limit (the no-limit flag).
	// Gerrit ignores it for anonymous requests.
	NoLimit bool
	// Options are endpoint-specific o= flags (e.g. "DETAILS", "CURRENT_REVISION").
	Options []string
}

// defaultPageSize is used by the *All / *Iter helpers when no limit is given.
const defaultPageSize = 200

// iterPages drives offset-based pagination, invoking yield once per non-empty
// page. fetch returns one page, whether more pages follow (typically Gerrit's
// _more_* marker on the last element) and an error. Iteration stops on an empty
// page, when more is false, when yield returns an error, or on a fetch error.
func iterPages[T any](fetch func(start int) (page []T, more bool, err error), yield func([]T) error) error {
	start := 0
	for {
		page, more, err := fetch(start)
		if err != nil {
			return err
		}
		if len(page) == 0 {
			return nil
		}
		if err := yield(page); err != nil {
			return err
		}
		if !more {
			return nil
		}
		start += len(page)
	}
}

// listAllPages collects every page into one slice.
func listAllPages[T any](fetch func(start int) (page []T, more bool, err error)) ([]T, error) {
	var all []T
	err := iterPages(fetch, func(page []T) error {
		all = append(all, page...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return all, nil
}
