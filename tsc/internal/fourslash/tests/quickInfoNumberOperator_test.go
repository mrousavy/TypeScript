package fourslash_test

import (
	"testing"

	"github.com/microsoft/TypeScript/tsc/internal/fourslash"
	"github.com/microsoft/TypeScript/tsc/internal/testutil"
)

func TestQuickInfoNumberOperator(t *testing.T) {
	t.Parallel()
	defer testutil.RecoverAndFail(t, "Panic on fourslash test")
	const content = `type Duration = number & { readonly duration: unique symbol };
type Instant = number & { readonly instant: unique symbol } & NumberOperator<"-", Instant, Instant, Duration>;
declare const earlier: Instant, later: Instant;
const /**/elapsed = later - earlier;`

	f, done := fourslash.NewFourslash(t, nil /*capabilities*/, content)
	defer done()
	f.VerifyQuickInfoAt(t, "", "const elapsed: Duration", "")
}
