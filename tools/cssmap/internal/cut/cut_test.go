package cut_test

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/tools/cssmap/internal/cut"
)

const (
	text   cut.Home = "text"
	core   cut.Home = "core"
	sheets cut.Home = "sheets"

	unplaced cut.Home = cut.Unplaced
)

// study is the small package of testdata against a plan of three homes:
// the text may name the sheets, the sheets the core, the core nothing.
func study(t *testing.T) *cut.Study {
	t.Helper()
	pkg, err := cut.Load("testdata/css", "example.com/css", cut.Marks{
		Tokens: []string{"Token"},
		Engine: []string{"Computed", "ctx"},
	})
	require.NoError(t, err)

	return cut.NewStudy(pkg, &cut.Plan{
		Homes: []cut.Home{text, core, sheets},
		Files: map[string]cut.Home{
			"engine.go": core,
			"read.go":   text,
			"sheet.go":  sheets,
			"table.go":  core,
			"token.go":  text,
		},
		Language: text,
		Imports: map[cut.Home][]cut.Home{
			text:   {sheets},
			sheets: {core},
		},
		Outside: []cut.Home{text},
	})
}

func find(t *testing.T, s *cut.Study, name string) *cut.Decl {
	t.Helper()
	at := slices.IndexFunc(s.Decls, func(d *cut.Decl) bool { return d.Name == name })
	require.GreaterOrEqual(t, at, 0, name)

	return s.Decls[at]
}

func called(decls []*cut.Decl) []string {
	var names []string
	for _, d := range decls {
		names = append(names, d.Name)
	}

	return names
}

func TestADeclarationTellsWhatItNames(t *testing.T) {
	s := study(t)

	next := find(t, s, "ctx.next")

	assert.Equal(t, []string{"ctx", "sheet", "sheet.first"}, called(next.Names))
	assert.Equal(t, "ctx", next.Of.Name)
	assert.True(t, next.Engine)
	assert.False(t, next.Token)
	assert.Equal(t, []string{"shard"}, find(t, s, "names").Internal)
	assert.True(t, find(t, s, "kwAuto").Constant)
}

func TestTestsAreLeftOut(t *testing.T) {
	assert.NotContains(t, called(study(t).Decls), "tested")
}

func TestTheConstantsOfAnIotaBlockAreOneDeclaration(t *testing.T) {
	s := study(t)

	var names []string
	for _, n := range s.Exported {
		names = append(names, n.Name)
		if n.Name == "Moving" {
			assert.Same(t, find(t, s, "Still"), n.Decl)
		}
	}

	assert.Equal(t, []string{"Computed", "Moving", "Still", "Token"}, names)
}

func TestAFileIsOnOneSideOrBoth(t *testing.T) {
	s := study(t)

	sides := map[string]cut.Side{}
	for _, f := range s.Files {
		sides[f.Name] = s.Side(f)
	}

	assert.Equal(t, map[string]cut.Side{
		"engine.go": cut.Free,
		"read.go":   cut.Both,
		"sheet.go":  cut.Free,
		"table.go":  cut.Leak,
		"token.go":  cut.Readers,
	}, sides)
}

func TestWhatStopsAFile(t *testing.T) {
	s := study(t)

	engine := s.Stop("engine.go")
	assert.Zero(t, engine.Leaves)
	assert.Equal(t, map[cut.Home][]string{sheets: {"sheet.go"}}, engine.Names)
	assert.Empty(t, engine.Internal, "the core may import what is internal")

	assert.Equal(t, map[cut.Home][]string{core: {"engine.go"}}, s.Stop("read.go").Names)
	assert.Empty(t, s.Stop("sheet.go").Names)

	table := s.Stop("table.go")
	assert.Equal(t, 4, table.Leaves, "what names a token goes to the text")
	assert.Equal(t, 2, table.Stay)
	assert.Equal(t, []string{"prop"}, table.Parted)
}

func TestAMethodThatPartsFromItsTypeIsTold(t *testing.T) {
	s := study(t)
	s.Plan.Decls = map[string]cut.Home{"sheet.first": core}

	assert.True(t, s.Plan.Parted(find(t, s, "sheet.first")))
	assert.Equal(t, 1, s.Stop("sheet.go").Leaves)

	s.Plan.Decls = map[string]cut.Home{"sheet": core}

	assert.Equal(t, []string{"sheet"}, s.Stop("sheet.go").Parted)
}

func TestTheEdgesRefusedComeFirst(t *testing.T) {
	edges := study(t).Edges()

	require.NotEmpty(t, edges)
	assert.False(t, edges[0].Allowed)
	assert.Equal(t, text, edges[0].From)
	assert.Equal(t, core, edges[0].To)
	assert.True(t, edges[len(edges)-1].Allowed)
	assert.Equal(t, sheets, edges[len(edges)-1].From)
}

func TestAKnotIsToldWithTheTypesThatTieIt(t *testing.T) {
	knots := study(t).Knots()

	require.Len(t, knots, 2)
	assert.ElementsMatch(t, []string{"ctx", "ctx.run", "ctx.next", "sheet", "sheet.first"}, called(knots[0].Decls))
	assert.Equal(t, []string{"engine.go", "sheet.go"}, knots[0].Files)
	assert.Equal(t, map[cut.Home]int{core: 3, sheets: 2}, knots[0].Homes)
	assert.Equal(t, []cut.Hinge{{Type: "ctx", Left: 4}}, knots[0].Hinges)
	assert.Equal(t, []string{"prop", "prop.painted"}, called(knots[1].Decls))
}

func TestTheSetsOfAHomeAndTheFilesReady(t *testing.T) {
	s := study(t)

	sets := s.Sets(core)
	assert.Empty(t, sets.Together)
	assert.Equal(t, []string{"engine.go", "table.go"}, sets.Alone)
	assert.Equal(t, [][]string{{"engine.go", "sheet.go"}}, sorted(s.FileCycles()))
	assert.Equal(t, []string{"token.go"}, s.Ready())
}

func sorted(groups [][]string) [][]string {
	for _, group := range groups {
		slices.Sort(group)
	}

	return groups
}

func TestTheRowsOfThePropertyTable(t *testing.T) {
	assert.ElementsMatch(t, []cut.Row{
		{Property: "align", Builder: "field", Files: []string{"read.go"}},
		{Property: "depth", Builder: cut.ByHand, Files: []string{"read.go"}, Flagged: true},
		{Property: "own", Builder: cut.ByHand, Files: []string{"read.go"}},
		{Property: `"side-" + side`, Builder: "field", Files: []string{"table.go"}},
	}, study(t).Rows)
}

func TestAFileWithoutAHomeAndOneThatIsGone(t *testing.T) {
	s := study(t)
	delete(s.Plan.Files, "read.go")
	s.Plan.Files["old.go"] = core

	assert.Equal(t, []string{"read.go"}, s.Plan.Homeless(s.Package))
	assert.Equal(t, []string{"old.go"}, s.Plan.Gone(s.Package))
}

// Nothing is known of where an unplaced file goes, so it stops no other,
// and it is not said to be ready.
func TestAnUnplacedFileStopsNothingAndIsNotReady(t *testing.T) {
	s := study(t)
	delete(s.Plan.Files, "sheet.go")

	assert.Equal(t, unplaced, s.Plan.Of(find(t, s, "sheet")))
	assert.Empty(t, s.Stop("engine.go").Names)
	assert.NotContains(t, s.Ready(), "sheet.go")
	for _, e := range s.Edges() {
		assert.NotContains(t, []cut.Home{e.From, e.To}, unplaced)
	}
	for _, k := range s.Knots() {
		assert.NotContains(t, k.Homes, unplaced)
	}
}

func TestTheUsersOfAName(t *testing.T) {
	users, err := cut.Users("testdata/user", "game", "example.com/css")

	require.NoError(t, err)
	assert.Equal(t, map[string][]string{
		"Moving": {"game"},
		"Still":  {"game", "game/deep"},
	}, users)
}

func TestCyclesComeTheLargestFirst(t *testing.T) {
	next := map[int][]int{1: {2}, 2: {1}, 3: {4, 1}, 4: {5}, 5: {3}, 6: {3}}

	groups := cut.Cycles([]int{1, 2, 3, 4, 5, 6}, func(n int) []int { return next[n] })

	require.Len(t, groups, 2)
	assert.ElementsMatch(t, []int{3, 4, 5}, groups[0])
	assert.ElementsMatch(t, []int{1, 2}, groups[1])
}

func TestAFolderWithoutGoIsRefused(t *testing.T) {
	_, err := cut.Load("testdata", "example.com/none", cut.Marks{})

	assert.ErrorContains(t, err, "holds no Go file")
}
