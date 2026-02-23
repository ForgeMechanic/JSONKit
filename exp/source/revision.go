package source

// Revision is part of the experimental JSONKit API.
type Revision int64

// Revisioned is part of the experimental JSONKit API.
type Revisioned interface {
	Revision() Revision
}
