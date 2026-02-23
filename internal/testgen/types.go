package testgen

import "github.com/forgemechanic/jsonkit/exp/profile"

type Shape uint8

const (
	ShapeMixed Shape = iota
	ShapeObjectHeavy
	ShapeArrayHeavy
	ShapeScalarHeavy
)

type FaultKind string

const (
	FaultMissingComma          FaultKind = "missing_comma"
	FaultMissingClosingBrace   FaultKind = "missing_closing_brace"
	FaultMissingClosingBracket FaultKind = "missing_closing_bracket"
	FaultExtraComma            FaultKind = "extra_comma"
	FaultInvalidToken          FaultKind = "invalid_token"
	FaultUnterminatedString    FaultKind = "unterminated_string"
	FaultMalformedNumber       FaultKind = "malformed_number"
	FaultInvalidEscape         FaultKind = "invalid_escape"
	FaultInvalidCommentClosure FaultKind = "invalid_comment_closure"
)

type FaultSpec struct {
	Kind FaultKind
	// Occurrence is 0-based by matching token kind in scan order.
	// Use -1 for deterministic random targeting controlled by seed.
	Occurrence int
}

type FaultPlan struct {
	Faults []FaultSpec
	// RandomCount appends deterministic random faults after explicit Faults.
	RandomCount int
}

type Params struct {
	Seed    int64
	Profile profile.Profile

	Shape Shape

	MaxDepth     int
	AvgBranching int
	MaxBranching int
	TargetNodes  int

	StringMin int
	StringMax int

	EmitWhitespace     bool
	EmitComments       bool
	EmitTrailingCommas bool

	FaultPlan FaultPlan
}

type Summary struct {
	Objects    int
	Arrays     int
	Members    int
	Scalars    int
	MaxDepth   int
	TotalNodes int
	Bytes      int
}

type InjectedFault struct {
	Kind       FaultKind
	Occurrence int
	Offset     int64
	Applied    bool
	Detail     string
}

type Metadata struct {
	Seed    int64
	Profile profile.ProfileID
	Params  Params
	Summary Summary
	Faults  []InjectedFault
}

type Artifact struct {
	Text     []byte
	Metadata Metadata
}

func DefaultParams(seed int64, p profile.Profile) Params {
	return Params{
		Seed:               seed,
		Profile:            p,
		Shape:              ShapeMixed,
		MaxDepth:           6,
		AvgBranching:       3,
		MaxBranching:       6,
		TargetNodes:        256,
		StringMin:          3,
		StringMax:          12,
		EmitWhitespace:     true,
		EmitComments:       false,
		EmitTrailingCommas: false,
	}
}
