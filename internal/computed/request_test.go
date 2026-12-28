package computed_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/computed"
)

func TestAPictureWithoutModifiersIsNamedByItsAddress(t *testing.T) {
	t.Parallel()

	name := computed.RequestAddress("a.png", computed.RequestModifiers{})

	assert.Equal(t, "a.png", name)
}

func TestAPicturesNameGivesItsAddressAndModifiersBack(t *testing.T) {
	t.Parallel()

	for _, modifiers := range []computed.RequestModifiers{
		{},
		{CrossOrigin: computed.CrossOriginAnonymous},
		{ReferrerPolicy: computed.ReferrerPolicyNoReferrer},
		{Integrity: "sha384-abc sha512-def"},
		{
			CrossOrigin:    computed.CrossOriginUseCredentials,
			ReferrerPolicy: computed.ReferrerPolicyOrigin,
			Integrity:      "sha256-x",
		},
	} {
		for _, address := range []string{"", "a.png", "https://art.test/a b.png?x=1#y", "data:image/png;base64,AA=="} {
			name := computed.RequestAddress(address, modifiers)
			gotAddress, gotModifiers := computed.RequestAt(name)

			assert.Equal(t, address, gotAddress)
			assert.Equal(t, modifiers, gotModifiers)
		}
	}
}

func TestANameCutShortIsAnAddress(t *testing.T) {
	t.Parallel()

	address, modifiers := computed.RequestAt("request\x00anonymous")

	assert.Equal(t, "request\x00anonymous", address)
	assert.Zero(t, modifiers)
}
