package css

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lantervale/ember/internal/dom"
)

// functionCase is a sheet and what it gives --actual on #target. Most are WPT's, of
// css-mixins/functions; the rest was read in Chrome 158 (ember#1153).
type functionCase struct {
	name  string
	sheet string
	want  string
}

// A parameter given no argument, an invalid one or one of another type takes its
// default, which reads the other parameters; without one, a missing argument makes
// the call invalid.
func TestAParameterTakesItsDefault(t *testing.T) {
	t.Parallel()

	checkFunctions(t, []functionCase{
		{
			name: "default referencing another parameter",
			sheet: `
@function --f(--x, --y: var(--x)) {
	result: var(--x) var(--y);
}
#target {
	--x: FAIL;
	--y: FAIL;
	--actual: --f(5px);
}`,
			want: "5px 5px",
		},
		{
			name: "default referencing another parameter, local interference",
			sheet: `
@function --f(--x, --y: var(--x)) {
	--x: 17px;
	result: var(--x) var(--y);
}
#target {
	--x: FAIL;
	--y: FAIL;
	--actual: --f(5px);
}`,
			want: "17px 5px",
		},
		{
			name: "default referencing another defaulted parameter",
			sheet: `
@function --f(--x: 5px, --y: var(--x)) {
	result: var(--x) var(--y);
}
#target {
	--x: FAIL;
	--y: FAIL;
	--actual: --f();
}`,
			want: "5px 5px",
		},
		{
			name: "default referencing a later parameter",
			sheet: `
@function --f(--a: var(--b), --b: 3px) {
	result: var(--a, invalid) var(--b);
}
#target {
	--b: FAIL;
	--actual: --f();
}`,
			want: "invalid 3px",
		},
		{
			name: "default referencing a later parameter, with a fallback",
			sheet: `
@function --f(--a: var(--b, 7px), --b: 3px) {
	result: var(--a) var(--b);
}
#target {
	--b: FAIL;
	--actual: --f();
}`,
			want: "7px 3px",
		},
		{
			name: "typed default with reference",
			sheet: `
@function --f(--x: 5px, --y <length>: calc(var(--x) + 1px)) {
	result: var(--x) var(--y);
}
#target {
	--x: FAIL;
	--y: FAIL;
	--actual: --f();
}`,
			want: "5px 6px",
		},
		{
			name: "iACVT arguments are defaulted",
			sheet: `
@function --f(--x: 1, --y, --z: 3) {
	result: var(--x) var(--y) var(--z);
}
#target {
	--actual: --f(var(--unknown), 2, var(--unknown));
}`,
			want: "1 2 3",
		},
		{
			name: "iACVT arguments are defaulted, typed",
			sheet: `
@function --f(--x <number>: 1, --y <number>, --z <number>: 3) {
	result: var(--x) var(--y) var(--z);
}
#target {
	--actual: --f(var(--unknown), 2, var(--unknown));
}`,
			want: "1 2 3",
		},
		{
			name: "arguments are defaulted on type mismatch",
			sheet: `
@function --f(--x <number>: 1, --y <number>, --z <number>: 3) {
	result: var(--x) var(--y) var(--z);
}
#target {
	--actual: --f(red, 2, 360deg);
}`,
			want: "1 2 3",
		},
		{
			name: "missing only argument",
			sheet: `
@function --f(--x) {
	result: 10px;
}
#target {
	--actual: --f();
}`,
			want: "",
		},
		{
			name: "missing one argument of several",
			sheet: `
@function --f(--x, --y, --z) {
	result: 10px;
}
#target {
	--actual: --f(1, 2);
}`,
			want: "",
		},
	})
}

// A keyword every property takes is worked out where it stands: in a function initial
// is the parameter's own value and inherit the caller's; the others are no value.
func TestAKeywordIsWorkedOutInTheFunction(t *testing.T) {
	t.Parallel()

	checkFunctions(t, []functionCase{
		{
			name: "local variable with initial keyword",
			sheet: `
@function --f(--x: FAIL1) {
	--x: FAIL2;
	--x: initial;
	result: var(--x);
}
#target {
	--actual: --f(PASS);
}`,
			want: "PASS",
		},
		{
			name: "local variable with initial keyword, defaulted",
			sheet: `
@function --f(--x: PASS) {
	--x: FAIL;
	--x: initial;
	result: var(--x);
}
#target {
	--actual: --f();
}`,
			want: "PASS",
		},
		{
			name: "local variable with initial keyword, no value via IACVT-capture",
			sheet: `
@function --f(--x) {
	--x: FAIL;
	--x: initial;
	result: var(--x, PASS);
}
#target {
	--actual: --f(var(--unknown));
}`,
			want: "PASS",
		},
		{
			name: "default with initial keyword",
			sheet: `
@function --f(--x: initial) {
	result: var(--x, PASS);
}
#target {
	--actual: --f();
}`,
			want: "PASS",
		},
		{
			name: "initial appearing via fallback",
			sheet: `
@function --f(--x: PASS) {
	--x: var(--unknown, initial);
	result: var(--x);
}
#target {
	--actual: --f();
}`,
			want: "PASS",
		},
		{
			name: "local variable with initial keyword, typed",
			sheet: `
@function --f(--x <length>: 10px) {
	--x: 20px;
	--x: initial;
	result: var(--x);
}
#target {
	--actual: --f(5px);
}`,
			want: "5px",
		},
		{
			name: "local variable with initial keyword, typed, defaulted",
			sheet: `
@function --f(--x <length>: 10px) {
	--x: 20px;
	--x: initial;
	result: var(--x);
}
#target {
	--actual: --f();
}`,
			want: "10px",
		},
		{
			name: "local variable with initial keyword, typed, invalid argument",
			sheet: `
@function --f(--x <length>: 10px) {
	--x: 20px;
	--x: initial;
	result: var(--x);
}
#target {
	--actual: --f(red);
}`,
			want: "10px",
		},
		{
			name: "local variable with initial keyword, complex typed",
			sheet: `
@function --f(--x type(<length> | auto): auto) {
	--x: 20px;
	--x: initial;
	result: var(--x);
}
#target {
	--actual: --f(5px);
}`,
			want: "5px",
		},
		{
			name: "local variable with inherit keyword",
			sheet: `
@function --f(--x: FAIL1) {
	--x: FAIL2;
	--x: inherit;
	result: var(--x);
}
#target {
	--x: PASS;
	--actual: --f(FAIL3);
}`,
			want: "PASS",
		},
		{
			name: "local variable with inherit keyword (nested)",
			sheet: `
@function --f(--x: FAIL1) {
	--x: FAIL2;
	--x: inherit;
	result: var(--x);
}
@function --g(--x) {
	--x: PASS;
	result: --f(FAIL3);
}
#target {
	--actual: --g(FAIL4);
}`,
			want: "PASS",
		},
		{
			name: "inheriting an invalid value",
			sheet: `
@function --f(--x) {
	--x: FAIL2;
	--x: inherit;
	result: var(--x, PASS);
}
@function --g() {
	--x: var(--unknown);
	result: --f(FAIL1);
}
#target {
	--actual: --g();
}`,
			want: "PASS",
		},
		{
			name: "default with inherit keyword",
			sheet: `
@function --f(--x: inherit) {
	result: var(--x);
}
#target {
	--x: PASS1;
	--actual: --f() --f(PASS2);
}`,
			want: "PASS1 PASS2",
		},
		{
			name: "default with inherit keyword (nested)",
			sheet: `
@function --f(--x: inherit) {
	result: var(--x);
}
@function --g() {
	--x: PASS1;
	result: --f() --f(PASS2);
}
#target {
	--x: FAIL;
	--actual: --g();
}`,
			want: "PASS1 PASS2",
		},
		{
			name: "local with the unset keyword",
			sheet: `
@function --f() {
	--x: unset;
	result: var(--x, PASS);
}
#target {
	--actual: --f();
}`,
			want: "PASS",
		},
		{
			name: "local with the revert keyword",
			sheet: `
@function --f() {
	--x: revert;
	result: var(--x, PASS);
}
#target {
	--actual: --f();
}`,
			want: "PASS",
		},
		{
			name: "local with the revert-layer keyword",
			sheet: `
@function --f() {
	--x: revert-layer;
	result: var(--x, PASS);
}
#target {
	--actual: --f();
}`,
			want: "PASS",
		},
		{
			name: "local with the revert-rule keyword",
			sheet: `
@function --f() {
	--x: revert-rule;
	result: var(--x, PASS);
}
#target {
	--actual: --f();
}`,
			want: "PASS",
		},
		{
			name: "keyword can be returned from function into local variable",
			sheet: `
@function --f() {
	result: initial;
}
@function --g(--x: PASS) {
	--x: FAIL1;
	--x: --f();
	result: var(--x, FAIL2);
}
#target {
	--actual: --g();
}`,
			want: "PASS",
		},
		{
			name: "cSS-wide keywords are interpreted locally (initial)",
			sheet: `
@function --f(--c: green) {
	result: if(style(--c: initial): PASS; else: FAIL);
}
@function --g() {
	--c: red;
	result: --f();
}
#target {
	--actual: --g();
}`,
			want: "PASS",
		},
		{
			name: "cSS-wide keywords are interpreted locally (inherit)",
			sheet: `
@function --f(--c: red) {
	--c: green;
	result: if(style(--c: inherit): PASS; else: FAIL);
}
@function --g() {
	--c: green;
	result: --f();
}
#target {
	--actual: --g();
}`,
			want: "PASS",
		},
		{
			name: "cSS-wide keywords are interpreted locally (guaranteed-invalid, initial)",
			sheet: `
@function --f() {
	result: if(style(--c: initial): PASS; else: FAIL);
}
#target {
	--actual: --f();
}`,
			want: "PASS",
		},
		{
			name: "cSS-wide keywords are interpreted locally (guaranteed-invalid, unset)",
			sheet: `
@function --f() {
	result: if(style(--c: unset): PASS; else: FAIL);
}
#target {
	--actual: --f();
}`,
			want: "PASS",
		},
		{
			name: "a query on the element for inherit",
			sheet: `
#parent {
	--c: green;
}
#target {
	--actual: if(style(--c: inherit): PASS; else: FAIL);
}`,
			want: "PASS",
		},
		{
			name: "a query on the element for initial",
			sheet: `
#target {
	--c: green;
	--actual: if(style(--c: initial): FAIL; else: PASS);
}`,
			want: "PASS",
		},
		{
			name: "a query on the element for the initial of a registration",
			sheet: `
@property --c {
	syntax: "<length>";
	inherits: false;
	initial-value: 3px;
}
#target {
	--actual: if(style(--c: unset): PASS; else: FAIL);
}`,
			want: "PASS",
		},
		{
			name: "a query for a keyword of the cascade",
			sheet: `
#target {
	--actual: if(style(--c: revert): FAIL; else: PASS);
}`,
			want: "PASS",
		},
		{
			name: "unset on a parameter is no value",
			sheet: `
@function --f(--x: d) {
	--x: unset;
	result: var(--x, none);
}
#target {
	--x: element;
	--actual: --f(arg);
}`,
			want: "none",
		},
		{
			name: "unset as a default is no value",
			sheet: `
@function --f(--x: unset) {
	result: var(--x, none);
}
#target {
	--x: element;
	--actual: --f();
}`,
			want: "none",
		},
		{
			name: "revert on a parameter is no value",
			sheet: `
@function --f(--x: d) {
	--x: revert;
	result: var(--x, none);
}
#target {
	--x: element;
	--actual: --f(arg);
}`,
			want: "none",
		},
		{
			name: "revert as a default is no value",
			sheet: `
@function --f(--x: revert) {
	result: var(--x, none);
}
#target {
	--x: element;
	--actual: --f();
}`,
			want: "none",
		},
		{
			name: "revert-layer on a parameter is no value",
			sheet: `
@function --f(--x: d) {
	--x: revert-layer;
	result: var(--x, none);
}
#target {
	--x: element;
	--actual: --f(arg);
}`,
			want: "none",
		},
		{
			name: "revert-layer as a default is no value",
			sheet: `
@function --f(--x: revert-layer) {
	result: var(--x, none);
}
#target {
	--x: element;
	--actual: --f();
}`,
			want: "none",
		},
		{
			name: "revert-rule on a parameter is no value",
			sheet: `
@function --f(--x: d) {
	--x: revert-rule;
	result: var(--x, none);
}
#target {
	--x: element;
	--actual: --f(arg);
}`,
			want: "none",
		},
		{
			name: "revert-rule as a default is no value",
			sheet: `
@function --f(--x: revert-rule) {
	result: var(--x, none);
}
#target {
	--x: element;
	--actual: --f();
}`,
			want: "none",
		},
		{
			name: "inherit of a value of another type",
			sheet: `
@function --f(--x <length>: 7px) {
	--x: inherit;
	result: var(--x, none);
}
#target {
	--x: element;
	--actual: --f(4px);
}`,
			want: "none",
		},
		{
			name: "unset in a query is no value",
			sheet: `
@function --f(--x: d) {
	--x: element;
	result: if(style(--x: inherit): yes; else: no) if(style(--x: unset): yes; else: no);
}
#target {
	--x: element;
	--actual: --f(arg);
}`,
			want: "yes no",
		},
		{
			name: "unset in a query for a name without a value",
			sheet: `
@function --f() {
	result: if(style(--nope: unset): yes; else: no) if(style(--x: unset): yes; else: no);
}
#target {
	--x: element;
	--actual: --f();
}`,
			want: "yes no",
		},
	})
}

// The locals of a function in a cycle are invalid, all of them, whatever fallback
// one gives.
func TestLocalsInACycleAreInvalid(t *testing.T) {
	t.Parallel()

	checkFunctions(t, []functionCase{
		{
			name: "using cyclic values with no fallback",
			sheet: `
@function --f() {
		--y: var(--x, 1);
		--x: var(--y, 3);
		result: var(--x) var(--y);
}
#target {
	--actual: --f();
}`,
			want: "",
		},
		{
			name: "if() cycle in condition custom property through local",
			sheet: `
@function --f() {
	--x: if(style(--x): FAIL1; else: FAIL2;);
	result: var(--x, PASS);
}
#target {
	--x: 1px;
	--actual: --f();
}`,
			want: "PASS",
		},
		{
			name: "if() cycle in condition specified value through local",
			sheet: `
@function --f() {
	--x: if(style(--y: var(--x)): FAIL1; else: FAIL2;);
	result: var(--x, PASS);
}
#target {
	--y: 1px;
	--x: 1px;
	--actual: --f();
}`,
			want: "PASS",
		},
	})
}

// A parameter's type is its registration for a style() query, in its function and
// in those it calls.
func TestAParametersTypeHoldsInAQuery(t *testing.T) {
	t.Parallel()

	checkFunctions(t, []functionCase{
		{
			name: "a parameter retains its type",
			sheet: `
@function --f(--c <color>) {
	result: if(
		style(--c:red): PASS;
		else: FAIL);
}
#target {
	--actual: --f(#f00);
}`,
			want: "PASS",
		},
		{
			name: "a parameter type acts as a local registration",
			sheet: `
@function --f(--c <color>) {
	--c:#00f;
	result: if(
		style(--c:blue): PASS;
		else: FAIL);
}
#target {
	--actual: --f(#000);
}`,
			want: "PASS",
		},
		{
			name: "a parameter retains its type (parent stack frame)",
			sheet: `
@function --f() {
	result: if(
		style(--c:red): PASS;
		else: FAIL);
}
@function --g(--c <color>) {
	result: --f();
}
#target {
	--actual: --g(#f00);
}`,
			want: "PASS",
		},
		{
			name: "a parameter type acts as a local registration (parent stack frame)",
			sheet: `
@function --f() {
	result: if(
		style(--c:blue): PASS;
		else: FAIL);
}
@function --g(--c <color>) {
	--c:#00f;
	result: --f();
}
#target {
	--actual: --g(#f00);
}`,
			want: "PASS",
		},
	})
}

// A function that calls itself is invalid with every function in the cycle,
// whatever fallback one of them gives, and by a local nothing reads.
func TestAFunctionThatCallsItselfIsInvalid(t *testing.T) {
	t.Parallel()

	checkFunctions(t, []functionCase{
		{
			name: "through a local nothing reads",
			sheet: `
@function --f() {
	--unused: --f();
	result: FAIL;
}
#target {
	--tmp: --f();
	--actual: var(--tmp, PASS);
}`,
			want: "PASS",
		},
		{
			name: "through another function's local nothing reads",
			sheet: `
@function --f() {
	result: --g();
}
@function --g() {
	--unused: --f();
	result: FAIL;
}
#target {
	--tmp: --f();
	--actual: var(--tmp, PASS);
}`,
			want: "PASS",
		},
		{
			name: "in an argument, which is the caller's",
			sheet: `
@function --f(--x) {
	--y: var(--x);
	result: var(--y);
}
#target {
	--actual: --f(--f(PASS));
}`,
			want: "PASS",
		},
		{
			name: "a local nothing reads calls another function",
			sheet: `
@function --f() {
	--unused: --g();
	result: PASS;
}
@function --g() {
	result: FAIL;
}
#target {
	--actual: --f();
}`,
			want: "PASS",
		},
	})
}

func checkFunctions(t *testing.T, cases []functionCase) {
	t.Helper()

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			target := with(el(dom.Div, "target"), dom.NewText("one"))
			parent := with(el(dom.Div, "parent"), target)
			root := page(parent)
			sheets := []*Sheet{sheet(t, c.sheet)}

			NewTransitions().Compute(root, sheets)

			assert.Equal(t, c.want, customTextOf(styleOf(target), "--actual"))
		})
	}
}
