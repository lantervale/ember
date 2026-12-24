package cut_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lantervale/ember/tools/cssmap/internal/cut"
)

func loadTests(t *testing.T, s *cut.Study) *cut.Tests {
	t.Helper()
	tests, err := cut.LoadTests("testdata/css", "example.com/css", s.Package)
	require.NoError(t, err)
	require.Zero(t, tests.Unread)

	return tests
}

func TestATestIsOfTheHalfItNames(t *testing.T) {
	s := study(t)
	tests := loadTests(t, s)

	halves := map[string]cut.Half{}
	for i := range tests.All {
		halves[tests.All[i].Name] = s.Half(&tests.All[i])
	}

	assert.Equal(t, map[string]cut.Half{
		"TestTokens":                 cut.OfLanguage,
		"TestComputed":               cut.OfEngine,
		"TestPrivate":                cut.OfEngine,
		"TestResolvedThroughAHelper": cut.OfBoth,
		"TestExportedOfBoth":         cut.OfLanguage,
		"TestConstants":              cut.OfEither,
		"TestSecondName":             cut.OfEngine,
		"TestAPrivateField":          cut.OfBoth,
		"BenchmarkToken":             cut.OfLanguage,
		"ExampleComputed":            cut.OfEngine,
	}, halves)
}

func TestAFileIsOfTheHalvesOfItsTests(t *testing.T) {
	s := study(t)
	files := map[string]cut.TestFile{}
	for _, f := range s.TestFiles(loadTests(t, s)) {
		files[f.Name] = f
	}

	require.Len(t, files, 3)
	assert.Equal(t, cut.OfParts, files["outside_test.go"].Half)
	assert.Equal(t, cut.OfEither, files["skipped_test.go"].Half, "it holds no test")

	both := files["halves_test.go"]
	assert.Equal(t, cut.OfBoth, both.Half)
	assert.Len(t, both.Halves, 8)
	assert.Equal(t, 2, both.Count(cut.OfBoth))
	assert.ElementsMatch(t, []string{"Computed.shared", "ctx"}, both.Private,
		"a private field read is a way into what the type keeps private")
	assert.Contains(t, both.Language, "Token")
	assert.NotContains(t, both.Language, "kwAuto", "each half can have its own constants")
}
