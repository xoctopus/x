package codex_test

import (
	"errors"
	"fmt"
	"testing"

	. "github.com/xoctopus/x/codex"
	"github.com/xoctopus/x/testx/bdd"
)

func ExampleError() {
	fmt.Println(New(ECODE_UNDEFINED).Error())
	e0 := Errorf(ECODE__REASON1, "user message: %d", 1)
	fmt.Println(e0.Error())
	e1 := Wrap(ECODE__REASON1, errors.New("cause1"))
	fmt.Println(e1.Error())
	fmt.Printf("cause by unwrapping: %v\n", errors.Unwrap(e1))
	e2 := Wrapf(ECODE__REASON2, errors.New("cause2"), "user message: %s", "any")
	fmt.Println(e2.Error())
	fmt.Printf("detail: %s\n", e2.(Error).CodeDetail())

	fmt.Printf("expecting true errors.Is(e0, e1): %v\n", errors.Is(e0, e1))
	fmt.Printf("expecting false errors.Is(e1, e2): %v\n", errors.Is(e1, e2))
	fmt.Printf("expect ecode without Message: %s\n", New(ECode3(2)).Error())

	// Output:
	// [region:1] undefined
	// [region:2] reason1. user message: 1
	// [region:2] reason1. [cause: cause1]
	// cause by unwrapping: cause1
	// [region:3] reason2. user message: any. [cause: cause2]
	// detail: user message: any
	// expecting true errors.Is(e0, e1): true
	// expecting false errors.Is(e1, e2): false
	// expect ecode without Message: codex_test.ECode3[2]
}

func TestNew(t *testing.T) {
	bdd.From(t).Given("code implements HasMessageCode", func(t bdd.T) {
		e := New(ECODE__REASON1).(Error)
		t.When("format", func(t bdd.T) {
			t.Then("starts with code message", bdd.Equal(e.Error(), "[region:2] reason1"))
		})
		t.When("access", func(t bdd.T) {
			t.Then("code as int64", bdd.Equal(e.CodeValue(), int64(2)))
			t.Then("no detail", bdd.Equal(e.CodeDetail(), ""))
			t.Then("no cause", bdd.BeNil(e.Unwrap()))
		})
	})

	bdd.From(t).Given("code has no message", func(t bdd.T) {
		e := New(ECode3(2))
		t.When("format", func(t bdd.T) {
			t.Then("uses type and value", bdd.Equal(e.Error(), "codex_test.ECode3[2]"))
		})
	})

	bdd.From(t).Given("unsigned code", func(t bdd.T) {
		e := New(ECode4(9)).(Error)
		t.When("access", func(t bdd.T) {
			t.Then("code as int64", bdd.Equal(e.CodeValue(), int64(9)))
		})
	})
}

func TestErrorf(t *testing.T) {
	bdd.From(t).Given("format with args", func(t bdd.T) {
		e := Errorf(ECODE__REASON1, "user %d not found", 1).(Error)
		t.When("format", func(t bdd.T) {
			t.Then("detail appended", bdd.Equal(e.Error(), "[region:2] reason1. user 1 not found"))
		})
		t.When("access", func(t bdd.T) {
			t.Then("detail formatted", bdd.Equal(e.CodeDetail(), "user 1 not found"))
			t.Then("no cause", bdd.BeNil(e.Unwrap()))
		})
	})

	bdd.From(t).Given("empty format", func(t bdd.T) {
		e := Errorf(ECODE__REASON1, "").(Error)
		t.When("format", func(t bdd.T) {
			t.Then("same as New", bdd.Equal(e.Error(), "[region:2] reason1"))
		})
		t.When("access", func(t bdd.T) {
			t.Then("no detail", bdd.Equal(e.CodeDetail(), ""))
		})
	})
}

func TestWrap(t *testing.T) {
	bdd.From(t).Given("non-nil cause", func(t bdd.T) {
		cause := errors.New("sql: no rows")
		e := Wrap(ECODE__REASON1, cause).(Error)
		t.When("format", func(t bdd.T) {
			t.Then("cause appended", bdd.Equal(e.Error(), "[region:2] reason1. [cause: sql: no rows]"))
		})
		t.When("access", func(t bdd.T) {
			t.Then("cause excluded from detail", bdd.Equal(e.CodeDetail(), ""))
			t.Then("unwraps cause", bdd.Equal(e.Unwrap(), cause))
		})
	})

	bdd.From(t).Given("nil cause", func(t bdd.T) {
		t.When("wrap", func(t bdd.T) {
			t.Then("returns nil", bdd.BeNil(Wrap(ECODE__REASON1, nil)))
		})
	})
}

func TestWrapf(t *testing.T) {
	bdd.From(t).Given("non-nil cause", func(t bdd.T) {
		cause := errors.New("sql: no rows")
		e := Wrapf(ECODE__REASON2, cause, "user %d at %s", 1, "db").(Error)
		t.When("format", func(t bdd.T) {
			t.Then("detail and cause appended",
				bdd.Equal(e.Error(), "[region:3] reason2. user 1 at db. [cause: sql: no rows]"))
		})
		t.When("access", func(t bdd.T) {
			t.Then("cause excluded from detail", bdd.Equal(e.CodeDetail(), "user 1 at db"))
			t.Then("unwraps cause", bdd.Equal(e.Unwrap(), cause))
		})
	})

	bdd.From(t).Given("nil cause", func(t bdd.T) {
		t.When("wrap", func(t bdd.T) {
			t.Then("returns nil", bdd.BeNil(Wrapf(ECODE__REASON2, nil, "whatever")))
		})
	})
}

func TestIsCode(t *testing.T) {
	bdd.From(t).Given("chain carries code", func(t bdd.T) {
		err := fmt.Errorf("wrapped: %w", Errorf(ECODE__REASON1, "any"))
		t.When("match", func(t bdd.T) {
			t.Then("same code", bdd.BeTrue(IsCode(err, ECODE__REASON1)))
			t.Then("other code", bdd.BeFalse(IsCode(err, ECODE__REASON2)))
			t.Then("same value of other type", bdd.BeFalse(IsCode(err, ECode3(2))))
		})
	})
}

func TestIs(t *testing.T) {
	bdd.From(t).Given("chain carries code", func(t bdd.T) {
		err := fmt.Errorf("wrapped: %w", New(ECODE__REASON1))
		t.When("match type", func(t bdd.T) {
			t.Then("same type", bdd.BeTrue(Is[ECode](err)))
			t.Then("other type", bdd.BeFalse(Is[ECode2](err)))
		})
	})

	bdd.From(t).Given("chain without code", func(t bdd.T) {
		t.When("match type", func(t bdd.T) {
			t.Then("not found", bdd.BeFalse(Is[ECode](errors.New("any"))))
		})
	})
}

func TestAs(t *testing.T) {
	bdd.From(t).Given("chain carries code", func(t bdd.T) {
		err := fmt.Errorf("wrapped: %w", Wrap(ECODE__REASON1, New(ECode4(9))))
		t.When("same type", func(t bdd.T) {
			e, ok := As[ECode](err)
			t.Then("found", bdd.BeTrue(ok))
			t.Then("code", bdd.Equal(e.CodeValue(), int64(2)))
		})
		t.When("inner type", func(t bdd.T) {
			e, ok := As[ECode4](err)
			t.Then("found", bdd.BeTrue(ok))
			t.Then("code", bdd.Equal(e.CodeValue(), int64(9)))
		})
		t.When("other type", func(t bdd.T) {
			e, ok := As[ECode2](err)
			t.Then("not found", bdd.BeFalse(ok))
			t.Then("nil", bdd.BeNil(e))
		})
	})
}

func TestAsCode(t *testing.T) {
	bdd.From(t).Given("chain carries code", func(t bdd.T) {
		err := fmt.Errorf("wrapped: %w", New(ECODE__REASON1))
		t.When("same type", func(t bdd.T) {
			c, ok := AsCode[ECode](err)
			t.Then("found", bdd.BeTrue(ok))
			t.Then("typed code", bdd.Equal(c, ECODE__REASON1))
		})
		t.When("other type", func(t bdd.T) {
			c, ok := AsCode[ECode2](err)
			t.Then("not found", bdd.BeFalse(ok))
			t.Then("zero", bdd.Equal(c, ECode2(0)))
		})
	})
}

func TestCodableError(t *testing.T) {
	bdd.From(t).Given("error created by codex", func(t bdd.T) {
		err := New(ECODE__REASON1)
		t.When("assert", func(t bdd.T) {
			ce, ok := err.(CodableError[ECode])
			t.Then("asserted", bdd.BeTrue(ok))
			t.Then("typed code", bdd.Equal(ce.Code(), ECODE__REASON1))
		})
		t.When("assert other type", func(t bdd.T) {
			_, ok := err.(CodableError[ECode2])
			t.Then("not asserted", bdd.BeFalse(ok))
		})
	})

	bdd.From(t).Given("error not created by codex", func(t bdd.T) {
		err := fmt.Errorf("wrapped: %w", CustomError{code: ECODE__REASON2})
		t.When("look up in chain", func(t bdd.T) {
			var ce CodableError[ECode]
			t.Then("found", bdd.BeTrue(errors.As(err, &ce)))
			t.Then("typed code", bdd.Equal(ce.Code(), ECODE__REASON2))
		})
		t.When("AsCode", func(t bdd.T) {
			_, ok := AsCode[ECode](err)
			t.Then("limited to codex errors", bdd.BeFalse(ok))
		})
	})
}

func TestError_As(t *testing.T) {
	bdd.From(t).Given("node wrapping another code", func(t bdd.T) {
		err := Wrap(ECODE__REASON1, New(ECode4(4)))
		e := err.(Error)
		t.When("view node as capability of its code", func(t bdd.T) {
			var m HasMessageCode
			t.Then("viewed", bdd.BeTrue(e.As(&m)))
			t.Then("code message", bdd.Equal(m.Message(), "[region:2] reason1"))
		})
		t.When("view node as capability of inner code", func(t bdd.T) {
			var se StatusError
			t.Then("cause not looked into", bdd.BeFalse(e.As(&se)))
			t.Then("errors.As goes through chain", bdd.BeTrue(errors.As(err, &se)))
			t.Then("inner code", bdd.Equal(se.StatusCode(), 404))
		})
		t.When("invalid target", func(t bdd.T) {
			var m HasMessageCode
			t.Then("nil", bdd.BeFalse(e.As(nil)))
			t.Then("not pointer", bdd.BeFalse(e.As(m)))
		})
	})

	bdd.From(t).Given("chain with codes", func(t bdd.T) {
		inner := Wrap(ECODE__REASON1, New(ECode4(9)))
		err := fmt.Errorf("wrapped: %w", Wrap(ECode4(1), inner))
		t.When("errors.AsType", func(t bdd.T) {
			se, ok := errors.AsType[StatusError](err)
			t.Then("outer node takes precedence", bdd.BeTrue(ok))
			t.Then("outer code", bdd.Equal(se.StatusCode(), 401))
		})
		t.When("errors.AsType with Error", func(t bdd.T) {
			e, ok := errors.AsType[Error](inner)
			t.Then("served by node itself before As", bdd.BeTrue(ok))
			t.Then("node code", bdd.Equal(e.CodeValue(), int64(2)))
		})
	})
}

func TestError_Is(t *testing.T) {
	bdd.From(t).Given("errors carrying codes", func(t bdd.T) {
		t.When("compare", func(t bdd.T) {
			t.Then("same code", bdd.BeTrue(errors.Is(Errorf(ECODE__REASON1, "a"), New(ECODE__REASON1))))
			t.Then("other code", bdd.BeFalse(errors.Is(New(ECODE__REASON1), New(ECODE__REASON2))))
			t.Then("same value of other type", bdd.BeFalse(errors.Is(New(ECode3(2)), New(ECODE__REASON1))))
			t.Then("not codex error", bdd.BeFalse(New(ECODE__REASON1).(Error).Is(errors.New("any"))))
		})
	})
}

func TestCapabilityAccessors(t *testing.T) {
	bdd.From(t).Given("code with key, title and status", func(t bdd.T) {
		e := New(ORDER_ERROR__NOT_FOUND).(Error)
		t.When("read", func(t bdd.T) {
			t.Then("key", bdd.Equal(e.CodeKey(), "ORDER__NOT_FOUND"))
			t.Then("title", bdd.Equal(e.CodeTitle(), "the order does not exist"))
			t.Then("status", bdd.Equal(e.CodeStatus(), 404))
		})
	})

	bdd.From(t).Given("code without capabilities", func(t bdd.T) {
		e := New(ECode3(2)).(Error)
		t.When("read", func(t bdd.T) {
			t.Then("empty key", bdd.Equal(e.CodeKey(), ""))
			t.Then("empty title", bdd.Equal(e.CodeTitle(), ""))
			t.Then("zero status", bdd.Equal(e.CodeStatus(), 0))
		})
	})

	bdd.From(t).Given("cause containing format verbs", func(t bdd.T) {
		e := Wrapf(ECODE__REASON1, errors.New("100% failed %s"), "detail %d", 1).(Error)
		t.When("format", func(t bdd.T) {
			t.Then("cause kept verbatim", bdd.Equal(e.Error(), "[region:2] reason1. detail 1. [cause: 100% failed %s]"))
			t.Then("detail excludes cause", bdd.Equal(e.CodeDetail(), "detail 1"))
		})
	})
}
