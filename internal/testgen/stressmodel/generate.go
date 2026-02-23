package stressmodel

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/forgemechanic/jsonkit/exp/lex"
	"github.com/forgemechanic/jsonkit/exp/profile"
	"github.com/forgemechanic/jsonkit/exp/source"
)

type Tier string

const (
	TierSmall  Tier = "small"
	TierMedium Tier = "medium"
	TierLarge  Tier = "large"
)

type Options struct {
	Profile        profile.Profile
	FanoutEnvCount int
	FaultPlan      FaultPlan
}

type FaultKind string

const (
	FaultMissingComma      FaultKind = "missing_comma"
	FaultBadEscape         FaultKind = "bad_escape"
	FaultUnterminatedValue FaultKind = "unterminated_string"
	FaultTrailingJunk      FaultKind = "trailing_junk"
)

type FaultSpec struct {
	Kind       FaultKind
	Occurrence int
}

type FaultPlan struct {
	Faults      []FaultSpec
	RandomCount int
}

type InjectedFault struct {
	Kind       FaultKind
	Occurrence int
	Applied    bool
	Offset     int64
	Detail     string
}

type Summary struct {
	UserCount     int
	ProjectCount  int
	GroupCount    int
	ArtifactCount int
	EdgeCount     int
}

type Metadata struct {
	Seed      int64
	Tier      Tier
	Generated time.Time
	Summary   Summary
	Faults    []InjectedFault
}

type ArtifactPayload struct {
	Root     Root
	JSON     []byte
	Metadata Metadata
}

type tierSpec struct {
	userCount      int
	projectCount   int
	groupDepth     int
	groupBreadth   int
	artifactPerPrj int
	metricPoints   int
	longBlobBytes  int
}

func GenerateRoot(seed int64, tier Tier, opts Options) (Root, Metadata, error) {
	spec, err := specForTier(tier)
	if err != nil {
		return Root{}, Metadata{}, err
	}
	if opts.FanoutEnvCount <= 0 {
		opts.FanoutEnvCount = 3
	}
	if opts.Profile.ID == "" {
		p, ok := profile.Lookup(profile.ProfileStrict)
		if !ok {
			return Root{}, Metadata{}, fmt.Errorf("missing strict profile")
		}
		opts.Profile = p
	}

	rng := rand.New(rand.NewSource(seed))
	meta := Meta{
		Seed:      seed,
		Tier:      string(tier),
		CreatedAt: seededTime(seed, 0),
		Version:   "stress-v1",
	}
	root := Root{
		Meta:        meta,
		Users:       make([]User, 0, spec.userCount),
		Projects:    make(map[string]Project, spec.projectCount),
		Groups:      make([]Group, 0, spec.groupBreadth),
		Artifacts:   make([]Artifact, 0, spec.projectCount),
		Metrics:     make(map[string][]MetricPoint, spec.projectCount),
		Edges:       make([]Edge, 0, spec.projectCount*2),
		Index:       make([]IndexRow, 0, spec.projectCount),
		RawEnvelope: makeRawEnvelope(seed, tier),
		Settings: Settings{
			Features: map[string]bool{
				"strict":      opts.Profile.ID == profile.ProfileStrict,
				"comments":    opts.Profile.Has(profile.FeatureLineComments),
				"trailing":    opts.Profile.Has(profile.FeatureTrailingCommas),
				"singleQuote": opts.Profile.Has(profile.FeatureSingleQuotes),
			},
			Threshold: seededNumber(seed, 1),
			HardLimit: bigFromParts(seed, spec.projectCount+spec.userCount),
			Blob:      makeRawSettingsBlob(seed, spec.longBlobBytes),
			Modes: []LocalizedString{
				NewLocalizedSingle("safe"),
				NewLocalizedMap(map[string]string{"en": "balanced", "fr": "equilibre"}),
			},
			Raw: map[string]json.RawMessage{
				"observability": json.RawMessage(`{"enabled":true,"sample":0.25}`),
				"limits":        json.RawMessage(`{"burst":128,"steady":64}`),
			},
		},
		ProjectFanout:    make(map[string][]map[string]Project, opts.FanoutEnvCount),
		ProjectFanoutPtr: make(map[string][]map[string]*Project, opts.FanoutEnvCount),
	}

	projectKeys := make([]string, 0, spec.projectCount)
	for i := 0; i < spec.projectCount; i++ {
		id := "project-" + strconv.Itoa(i+1)
		project := generateProject(seed, rng, i, spec)
		root.Projects[id] = project
		projectKeys = append(projectKeys, id)
		root.Artifacts = append(root.Artifacts, project.Artifacts...)
		root.Metrics[id] = generateMetricSeries(seed, i, spec.metricPoints)
		root.Index = append(root.Index, IndexRow{
			Key:      id,
			Offset:   bigFromParts(seed, i+1),
			Active:   i%2 == 0,
			Category: []string{"app", "batch", "tooling"}[i%3],
			Raw:      rawByIndex(seed, i),
		})
		if i > 0 {
			root.Edges = append(root.Edges, Edge{
				From:   projectKeys[i-1],
				To:     id,
				Weight: json.Number(strconv.Itoa((i % 11) + 1)),
			})
		}
	}

	for i := 0; i < spec.userCount; i++ {
		root.Users = append(root.Users, generateUser(seed, rng, i, spec))
	}

	for g := 0; g < spec.groupBreadth; g++ {
		root.Groups = append(root.Groups, generateGroup(seed, rng, "group", g, spec.groupDepth, spec.userCount))
	}

	buildFanout(seed, rng, &root, projectKeys, opts.FanoutEnvCount)

	md := Metadata{
		Seed:      seed,
		Tier:      tier,
		Generated: seededTime(seed, 1),
		Summary: Summary{
			UserCount:     len(root.Users),
			ProjectCount:  len(root.Projects),
			GroupCount:    countGroups(root.Groups),
			ArtifactCount: len(root.Artifacts),
			EdgeCount:     len(root.Edges),
		},
	}
	return root, md, nil
}

func GenerateArtifact(seed int64, tier Tier, opts Options) (ArtifactPayload, error) {
	root, md, err := GenerateRoot(seed, tier, opts)
	if err != nil {
		return ArtifactPayload{}, err
	}
	raw, err := json.Marshal(root)
	if err != nil {
		return ArtifactPayload{}, err
	}
	applied, out := applyFaultPlan(raw, opts.FaultPlan, rand.New(rand.NewSource(seed+97)), opts.Profile)
	md.Faults = applied
	return ArtifactPayload{
		Root:     root,
		JSON:     out,
		Metadata: md,
	}, nil
}

func specForTier(tier Tier) (tierSpec, error) {
	switch tier {
	case TierSmall:
		return tierSpec{
			userCount:      5,
			projectCount:   3,
			groupDepth:     2,
			groupBreadth:   2,
			artifactPerPrj: 2,
			metricPoints:   8,
			longBlobBytes:  128,
		}, nil
	case TierMedium:
		return tierSpec{
			userCount:      500,
			projectCount:   200,
			groupDepth:     3,
			groupBreadth:   4,
			artifactPerPrj: 3,
			metricPoints:   16,
			longBlobBytes:  4096,
		}, nil
	case TierLarge:
		return tierSpec{
			userCount:      10000,
			projectCount:   1000,
			groupDepth:     4,
			groupBreadth:   6,
			artifactPerPrj: 4,
			metricPoints:   24,
			longBlobBytes:  32768,
		}, nil
	default:
		return tierSpec{}, fmt.Errorf("unknown tier %q", tier)
	}
}

func generateUser(seed int64, rng *rand.Rand, idx int, spec tierSpec) User {
	name := localizedByIndex(seed, idx)
	cred := credentialByIndex(idx)
	prof := Profile{
		Title:    localizedByIndex(seed+11, idx),
		Timezone: []string{"UTC", "America/Denver", "Europe/Paris", "Asia/Tokyo"}[idx%4],
		Language: []string{"en", "fr", "es", "ja"}[idx%4],
		Bio:      nastyString(seed, idx, idx%3 == 0),
		Labels: map[string]string{
			"team":   "team-" + strconv.Itoa((idx%9)+1),
			"region": []string{"us", "eu", "apac"}[idx%3],
		},
		NumericTags: map[string]json.Number{
			"score": seededNumber(seed, idx+2),
		},
	}
	return User{
		ID:         "user-" + strconv.Itoa(idx+1),
		Name:       name,
		Email:      "user" + strconv.Itoa(idx+1) + "@stress.local",
		PrimaryURL: URL("https://api.stress.local/u/" + strconv.Itoa(idx+1)),
		PrimaryIP:  IP(fmt.Sprintf("10.%d.%d.%d", (idx/65025)%255, (idx/255)%255, idx%255)),
		Credential: cred,
		Profile:    prof,
		Settings: map[string]json.Number{
			"rate": seededNumber(seed+13, idx+1),
		},
		Quota:       bigFromParts(seed, idx+spec.userCount+1),
		RawProfile:  rawByIndex(seed+31, idx),
		Preferences: rawByIndex(seed+47, idx+1),
	}
}

func generateProject(seed int64, rng *rand.Rand, idx int, spec tierSpec) Project {
	artifacts := make([]Artifact, 0, spec.artifactPerPrj)
	for i := 0; i < spec.artifactPerPrj; i++ {
		aidx := idx*spec.artifactPerPrj + i
		artifacts = append(artifacts, Artifact{
			ID:       "artifact-" + strconv.Itoa(aidx+1),
			Type:     []string{"jar", "container", "bundle", "report"}[aidx%4],
			Checksum: "sha256:" + strconv.FormatInt(int64(100000+aidx*97), 16),
			Size:     json.Number(strconv.Itoa((aidx % 10000) + 64)),
			Raw:      rawByIndex(seed+59, aidx),
		})
	}
	return Project{
		ID:         "project-" + strconv.Itoa(idx+1),
		Name:       localizedByIndex(seed+19, idx),
		Owner:      "owner-" + strconv.Itoa((idx%64)+1),
		Active:     idx%2 == 0,
		Endpoints:  []URL{URL("https://project.stress.local/" + strconv.Itoa(idx+1)), URL("https://backup.stress.local/" + strconv.Itoa(idx+1))},
		IPs:        []IP{IP(fmt.Sprintf("172.16.%d.%d", (idx/255)%255, idx%255)), IP(fmt.Sprintf("172.18.%d.%d", (idx/255)%255, idx%255))},
		Budget:     seededNumber(seed+23, idx+7),
		HardBudget: bigFromParts(seed+3, idx+700),
		Artifacts:  artifacts,
		RawConfig:  rawByIndex(seed+71, idx),
		MetricsHint: map[string]json.Number{
			"p50": seededNumber(seed+17, idx+1),
			"p95": seededNumber(seed+29, idx+1),
		},
	}
}

func generateMetricSeries(seed int64, projectIdx, count int) []MetricPoint {
	out := make([]MetricPoint, 0, count)
	for i := 0; i < count; i++ {
		out = append(out, MetricPoint{
			Timestamp: seededTime(seed, projectIdx*count+i+3),
			Value:     seededNumber(seed+41, (projectIdx+1)*(i+1)),
			Labels: map[string]string{
				"project": "project-" + strconv.Itoa(projectIdx+1),
				"slot":    strconv.Itoa(i),
			},
			Raw: rawByIndex(seed+83, projectIdx+i),
		})
	}
	return out
}

func generateGroup(seed int64, rng *rand.Rand, prefix string, idx, maxDepth, userCount int) Group {
	g := Group{
		ID:      prefix + "-" + strconv.Itoa(idx+1),
		Name:    "group-" + nastyString(seed+91, idx, false),
		Members: make([]string, 0, 4),
		Extra:   rawByIndex(seed+101, idx),
	}
	memberCount := 2 + (idx % 3)
	for i := 0; i < memberCount; i++ {
		g.Members = append(g.Members, "user-"+strconv.Itoa((idx+i)%max(1, userCount)+1))
	}
	if maxDepth <= 1 {
		return g
	}
	subCount := 1 + rng.Intn(2)
	g.Subgroups = make([]Group, 0, subCount)
	for s := 0; s < subCount; s++ {
		g.Subgroups = append(g.Subgroups, generateGroup(seed+int64(idx+1), rng, g.ID, s, maxDepth-1, userCount))
	}
	return g
}

func buildFanout(seed int64, rng *rand.Rand, root *Root, keys []string, envCount int) {
	if len(keys) == 0 {
		return
	}
	for envIdx := 0; envIdx < envCount; envIdx++ {
		env := []string{"dev", "stage", "prod", "qa", "dr"}[envIdx%5]
		rows := 2 + envIdx%3
		root.ProjectFanout[env] = make([]map[string]Project, 0, rows)
		root.ProjectFanoutPtr[env] = make([]map[string]*Project, 0, rows)
		for row := 0; row < rows; row++ {
			teamCount := 2 + (row % 3)
			m := make(map[string]Project, teamCount)
			mp := make(map[string]*Project, teamCount)
			for team := 0; team < teamCount; team++ {
				keyIdx := (envIdx*17 + row*11 + team*7 + int(seed%97)) % len(keys)
				k := "team-" + strconv.Itoa((envIdx+1)*10+team)
				proj := root.Projects[keys[keyIdx]]
				m[k] = proj
				if (envIdx+row+team)%5 == 0 {
					mp[k] = nil
				} else {
					copyProj := proj
					if (envIdx+team)%7 == 0 {
						copyProj.Active = !copyProj.Active
					}
					mp[k] = &copyProj
				}
			}
			root.ProjectFanout[env] = append(root.ProjectFanout[env], m)
			root.ProjectFanoutPtr[env] = append(root.ProjectFanoutPtr[env], mp)
		}
	}
}

func applyFaultPlan(in []byte, plan FaultPlan, rng *rand.Rand, p profile.Profile) ([]InjectedFault, []byte) {
	if len(plan.Faults) == 0 && plan.RandomCount <= 0 {
		return nil, in
	}
	specs := make([]FaultSpec, 0, len(plan.Faults)+plan.RandomCount)
	specs = append(specs, plan.Faults...)
	for i := 0; i < plan.RandomCount; i++ {
		specs = append(specs, FaultSpec{
			Kind:       randomFaultKind(rng),
			Occurrence: -1,
		})
	}

	out := append([]byte(nil), in...)
	applied := make([]InjectedFault, 0, len(specs))
	for _, spec := range specs {
		var f InjectedFault
		out, f = applyOneFault(out, spec, rng, p)
		applied = append(applied, f)
	}
	return applied, out
}

func randomFaultKind(rng *rand.Rand) FaultKind {
	kinds := []FaultKind{FaultMissingComma, FaultBadEscape, FaultUnterminatedValue, FaultTrailingJunk}
	return kinds[rng.Intn(len(kinds))]
}

func applyOneFault(in []byte, spec FaultSpec, rng *rand.Rand, p profile.Profile) ([]byte, InjectedFault) {
	info := InjectedFault{
		Kind:       spec.Kind,
		Occurrence: spec.Occurrence,
		Offset:     -1,
	}

	switch spec.Kind {
	case FaultTrailingJunk:
		out := append(append([]byte{}, in...), []byte(" @@@")...)
		info.Applied = true
		info.Offset = int64(len(in))
		info.Detail = "appended trailing junk"
		return out, info
	}

	lr := lex.Scan(source.NewBytes("stress-fault.json", in), p)
	switch spec.Kind {
	case FaultMissingComma:
		tok, ok := pickToken(lr.All, lex.KindComma, spec.Occurrence, rng)
		if !ok {
			info.Detail = "comma not found"
			return in, info
		}
		out := removeRange(in, tok.Span.Start, tok.Span.End)
		info.Applied = true
		info.Offset = tok.Span.Start
		info.Detail = "removed comma"
		return out, info
	case FaultBadEscape:
		tok, ok := pickToken(lr.All, lex.KindString, spec.Occurrence, rng)
		if !ok || tok.Span.End <= tok.Span.Start+1 {
			info.Detail = "string not found"
			return in, info
		}
		out := insertAt(in, tok.Span.End-1, []byte(`\x`))
		info.Applied = true
		info.Offset = tok.Span.End - 1
		info.Detail = "injected bad escape"
		return out, info
	case FaultUnterminatedValue:
		tok, ok := pickToken(lr.All, lex.KindString, spec.Occurrence, rng)
		if !ok || tok.Span.End <= tok.Span.Start+1 {
			info.Detail = "string not found"
			return in, info
		}
		out := removeRange(in, tok.Span.End-1, tok.Span.End)
		info.Applied = true
		info.Offset = tok.Span.End - 1
		info.Detail = "removed closing quote"
		return out, info
	default:
		info.Detail = "unsupported fault kind"
		return in, info
	}
}

func pickToken(tokens []lex.Token, kind lex.Kind, occurrence int, rng *rand.Rand) (lex.Token, bool) {
	matches := make([]lex.Token, 0, 16)
	for _, tok := range tokens {
		if tok.Kind == kind {
			matches = append(matches, tok)
		}
	}
	if len(matches) == 0 {
		return lex.Token{}, false
	}
	if occurrence < 0 {
		return matches[rng.Intn(len(matches))], true
	}
	if occurrence >= len(matches) {
		return lex.Token{}, false
	}
	return matches[occurrence], true
}

func removeRange(in []byte, start, end int64) []byte {
	if start < 0 {
		start = 0
	}
	if end < start {
		end = start
	}
	if start > int64(len(in)) {
		start = int64(len(in))
	}
	if end > int64(len(in)) {
		end = int64(len(in))
	}
	out := make([]byte, 0, len(in)-int(end-start))
	out = append(out, in[:start]...)
	out = append(out, in[end:]...)
	return out
}

func insertAt(in []byte, off int64, add []byte) []byte {
	if off < 0 {
		off = 0
	}
	if off > int64(len(in)) {
		off = int64(len(in))
	}
	out := make([]byte, 0, len(in)+len(add))
	out = append(out, in[:off]...)
	out = append(out, add...)
	out = append(out, in[off:]...)
	return out
}

func localizedByIndex(seed int64, idx int) LocalizedString {
	if idx%2 == 0 {
		return NewLocalizedSingle("name-" + nastyString(seed, idx, idx%9 == 0))
	}
	return NewLocalizedMap(map[string]string{
		"en": "name-" + strconv.Itoa(idx+1),
		"fr": "nom-" + strconv.Itoa(idx+1),
	})
}

func credentialByIndex(idx int) Credential {
	if idx%3 == 0 {
		return NewPasswordCredential("user"+strconv.Itoa(idx+1), "pass-"+strconv.Itoa(idx*17+11))
	}
	return NewOAuthCredential(
		[]string{"github", "google", "microsoft"}[idx%3],
		"acc-"+strconv.Itoa(idx*19+7),
		"ref-"+strconv.Itoa(idx*13+9),
		[]string{"read", "write"},
	)
}

func seededTime(seed int64, step int) time.Time {
	base := time.Unix(1700000000+seed%100000, 0).UTC()
	return base.Add(time.Duration(step*37) * time.Second).Add(time.Duration(step%1000) * time.Nanosecond)
}

func seededNumber(seed int64, n int) json.Number {
	x := math.Abs(float64((seed%1000)+int64(n*13))) / 7.0
	return json.Number(strconv.FormatFloat(x, 'f', 6, 64))
}

func bigFromParts(seed int64, n int) *big.Int {
	v := big.NewInt(seed)
	if v.Sign() < 0 {
		v.Neg(v)
	}
	v.Mul(v, big.NewInt(1000000))
	v.Add(v, big.NewInt(int64(n*n+17)))
	return v
}

func rawByIndex(seed int64, idx int) json.RawMessage {
	payload := map[string]any{
		"id":    idx + 1,
		"seed":  seed,
		"label": "raw-" + strconv.Itoa((idx%23)+1),
	}
	raw, _ := json.Marshal(payload)
	return json.RawMessage(raw)
}

func makeRawEnvelope(seed int64, tier Tier) json.RawMessage {
	payload := map[string]any{
		"kind":      "envelope",
		"seed":      seed,
		"tier":      tier,
		"signature": "stress-" + strconv.FormatInt(seed%1000000, 10),
	}
	raw, _ := json.Marshal(payload)
	return json.RawMessage(raw)
}

func makeRawSettingsBlob(seed int64, size int) json.RawMessage {
	if size < 16 {
		size = 16
	}
	builder := strings.Builder{}
	builder.Grow(size + 32)
	builder.WriteString(`{"blob":"`)
	for i := 0; i < size; i++ {
		builder.WriteByte(byte('a' + (int(seed)+i)%26))
	}
	builder.WriteString(`","seed":`)
	builder.WriteString(strconv.FormatInt(seed, 10))
	builder.WriteString(`}`)
	return json.RawMessage(builder.String())
}

func nastyString(seed int64, idx int, long bool) string {
	base := []string{
		`line\nbreak`,
		`tab\tvalue`,
		`quote\"mix`,
		`backslash\\path`,
		`unicode-π`,
		`unicode-日本`,
	}
	s := base[(idx+int(seed%17))%len(base)] + "-i" + strconv.Itoa(idx+1)
	if !long {
		return s
	}
	repeat := 8 + (idx % 5)
	return s + "-" + strings.Repeat("segment_", repeat)
}

func countGroups(groups []Group) int {
	total := 0
	var walk func([]Group)
	walk = func(in []Group) {
		for _, g := range in {
			total++
			if len(g.Subgroups) > 0 {
				walk(g.Subgroups)
			}
		}
	}
	walk(groups)
	return total
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
