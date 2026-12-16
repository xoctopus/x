package enumx_test

import (
	"testing"

	"github.com/xoctopus/x/enumx"
	. "github.com/xoctopus/x/testx"
)

type channel int

const (
	channelUnknown channel = iota
	channelOnline
	channelOffline
)

func (channel) EnumValues() []any {
	return []any{channelOnline, channelOffline}
}

type department int

const (
	deptUnknown department = iota
	deptApparel
	deptElectronics
)

func (department) EnumValues() []any {
	return []any{deptApparel, deptElectronics}
}

func (v department) Catalog() any {
	switch v {
	case deptApparel:
		return channelOnline
	case deptElectronics:
		return channelOffline
	default:
		return nil
	}
}

type category int

const (
	catUnknown  category = iota
	catClothing          // L1 -> deptApparel
	catMen               // L2 -> catClothing
	catMenTop            // L3 -> catMen
	catWomen             // L2 -> catClothing
	catPhone             // L1 -> deptElectronics
)

func (category) EnumValues() []any {
	return []any{
		catClothing,
		catMen,
		catMenTop,
		catWomen,
		catPhone,
	}
}

func (v category) Catalog() any {
	switch v {
	case catClothing:
		return deptApparel
	case catMen:
		return catClothing
	case catMenTop:
		return catMen
	case catWomen:
		return catClothing
	case catPhone:
		return deptElectronics
	default:
		return nil
	}
}

type sku int

const (
	skuUnknown    sku = iota
	skuTShirt         // -> catMenTop
	skuJacket         // -> catMenTop
	skuDress          // -> catWomen
	skuSmartPhone     // -> catPhone
)

func (sku) EnumValues() []any {
	return []any{skuTShirt, skuJacket, skuDress, skuSmartPhone}
}

func (v sku) Catalog() any {
	switch v {
	case skuTShirt, skuJacket:
		return catMenTop
	case skuDress:
		return catWomen
	case skuSmartPhone:
		return catPhone
	default:
		return nil
	}
}

type selfLoopEnum int

const (
	selfLoopA selfLoopEnum = 1
)

func (selfLoopEnum) EnumValues() []any { return []any{selfLoopA} }
func (v selfLoopEnum) Catalog() any {
	if v == selfLoopA {
		return selfLoopA
	}
	return nil
}

type cycleEnum int

const (
	cycleA cycleEnum = 1
	cycleB cycleEnum = 2
	cycleC cycleEnum = 3
)

func (cycleEnum) EnumValues() []any { return []any{cycleA, cycleB, cycleC} }
func (v cycleEnum) Catalog() any {
	switch v {
	case cycleA:
		return cycleB
	case cycleB:
		return cycleC
	case cycleC:
		return cycleA
	default:
		return nil
	}
}

type tailToCycleEnum int

const (
	tailNode tailToCycleEnum = 1
)

func (tailToCycleEnum) EnumValues() []any { return []any{tailNode} }
func (v tailToCycleEnum) Catalog() any {
	if v == tailNode {
		return cycleA
	}
	return nil
}

type nonComparableEnum struct {
	tags []string
}

func (nonComparableEnum) EnumValues() []any {
	return []any{nonComparableEnum{tags: []string{"x"}}}
}

func TestPath(t *testing.T) {
	t.Run("MultiLevelHeterogeneous", func(t *testing.T) {
		got := enumx.Path(skuTShirt)
		Expect(t, got, Equal([]any{
			skuTShirt,
			catMenTop,
			catMen,
			catClothing,
			deptApparel,
			channelOnline,
		}))
	})

	t.Run("RootAndNonCatalog", func(t *testing.T) {
		Expect(t, enumx.Path(channelOnline), Equal([]any{channelOnline}))
		Expect(t, enumx.Path(skuUnknown), Equal([]any{skuUnknown}))
		Expect(t, enumx.Path("plain"), Equal([]any{"plain"}))
	})

	t.Run("NilAndNonComparable", func(t *testing.T) {
		Expect(t, enumx.Path(nil), BeNil[[]any]())
		v := []int{1, 2}
		got := enumx.Path(v)
		Expect(t, len(got), Equal(1))
	})

	t.Run("CycleProtection", func(t *testing.T) {
		Expect(t, enumx.Path(selfLoopA), Equal([]any{selfLoopA}))
		Expect(t, enumx.Path(cycleA), Equal([]any{cycleA, cycleB, cycleC}))
	})
}

func TestAncestor(t *testing.T) {
	t.Run("FindDistinctTypes", func(t *testing.T) {
		ch, ok := enumx.Ancestor[channel](skuTShirt)
		Expect(t, ok, BeTrue())
		Expect(t, ch, Equal(channelOnline))

		dept, ok := enumx.Ancestor[department](skuTShirt)
		Expect(t, ok, BeTrue())
		Expect(t, dept, Equal(deptApparel))

		cat, ok := enumx.Ancestor[category](skuTShirt)
		Expect(t, ok, BeTrue())
		Expect(t, cat, Equal(catMenTop))
	})

	t.Run("ExcludeSelfInSelfReferentialType", func(t *testing.T) {
		parentCat, ok := enumx.Ancestor[category](catMenTop)
		Expect(t, ok, BeTrue())
		Expect(t, parentCat, Equal(catMen))

		_, ok = enumx.Ancestor[category](catClothing)
		Expect(t, ok, BeFalse())
	})

	t.Run("NotFoundNilAndCycle", func(t *testing.T) {
		_, ok := enumx.Ancestor[sku](skuTShirt)
		Expect(t, ok, BeFalse())

		_, ok = enumx.Ancestor[channel](nil)
		Expect(t, ok, BeFalse())

		_, ok = enumx.Ancestor[channel](skuUnknown)
		Expect(t, ok, BeFalse())

		_, ok = enumx.Ancestor[selfLoopEnum](selfLoopA)
		Expect(t, ok, BeFalse())

		_, ok = enumx.Ancestor[channel](cycleA)
		Expect(t, ok, BeFalse())
	})
}

func TestIsDescendantOf(t *testing.T) {
	Expect(t, enumx.IsDescendantOf(skuTShirt, catMenTop), BeTrue())
	Expect(t, enumx.IsDescendantOf(skuTShirt, catClothing), BeTrue())
	Expect(t, enumx.IsDescendantOf(skuTShirt, deptApparel), BeTrue())
	Expect(t, enumx.IsDescendantOf(skuTShirt, channelOnline), BeTrue())

	// Self is not a descendant of itself.
	Expect(t, enumx.IsDescendantOf(skuTShirt, skuTShirt), BeFalse())
	Expect(t, enumx.IsDescendantOf(selfLoopA, selfLoopA), BeFalse())

	// Unrelated / nil / non-comparable / cycle.
	Expect(t, enumx.IsDescendantOf(skuTShirt, channelOffline), BeFalse())
	Expect(t, enumx.IsDescendantOf(nil, channelOnline), BeFalse())
	Expect(t, enumx.IsDescendantOf(skuTShirt, nil), BeFalse())
	Expect(t, enumx.IsDescendantOf(skuTShirt, []int{1}), BeFalse())
	Expect(t, enumx.IsDescendantOf(cycleA, cycleC), BeTrue())
	Expect(t, enumx.IsDescendantOf(cycleA, channelOnline), BeFalse())
}

func TestBuildTree(t *testing.T) {
	t.Run("FullHeterogeneousTree", func(t *testing.T) {
		tree, err := enumx.BuildTree(sku(0), category(0), department(0), channel(0))
		Expect(t, err, Succeed())

		roots := tree.Roots()
		Expect(t, len(roots), Equal(2))
		Expect(t, roots[0].Value, Equal[any](channelOnline))
		Expect(t, roots[1].Value, Equal[any](channelOffline))

		node, ok := tree.Node(catMenTop)
		Expect(t, ok, BeTrue())
		Expect(t, node.Parent.Value, Equal[any](catMen))

		children := tree.Children(catMenTop)
		Expect(t, len(children), Equal(2))
		Expect(t, children[0].Value, Equal[any](skuTShirt))
		Expect(t, children[1].Value, Equal[any](skuJacket))

		Expect(t, tree.Leaves(channelOnline), Equal([]any{skuTShirt, skuJacket, skuDress}))
		Expect(t, tree.Leaves(channelOffline), Equal([]any{skuSmartPhone}))
		Expect(t, tree.Leaves(catClothing), Equal([]any{skuTShirt, skuJacket, skuDress}))
		Expect(t, tree.Leaves(skuTShirt), Equal([]any{skuTShirt}))
		Expect(t, tree.Leaves(skuUnknown), BeNil[[]any]())
		Expect(t, tree.Children(skuUnknown), BeNil[[]*enumx.Node]())
	})

	t.Run("AutoFillMissingAncestors", func(t *testing.T) {
		// Only pass leaf enum; all intermediate categories, departments, and root channels are auto-filled.
		tree, err := enumx.BuildTree(sku(0))
		Expect(t, err, Succeed())

		roots := tree.Roots()
		Expect(t, len(roots), Equal(2))
		Expect(t, roots[0].Value, Equal[any](channelOnline))
		Expect(t, roots[1].Value, Equal[any](channelOffline))

		_, ok := tree.Node(deptApparel)
		Expect(t, ok, BeTrue())
		Expect(t, tree.Leaves(channelOnline), Equal([]any{skuTShirt, skuJacket, skuDress}))
		Expect(t, tree.Leaves(channelOffline), Equal([]any{skuSmartPhone}))
	})

	t.Run("DeduplicateRepeatedEnums", func(t *testing.T) {
		tree, err := enumx.BuildTree(sku(0), sku(0), category(0), channel(0), channel(0))
		Expect(t, err, Succeed())

		Expect(t, len(tree.Roots()), Equal(2))
		Expect(t, len(tree.Children(catMenTop)), Equal(2))
		Expect(t, tree.Leaves(channelOnline), Equal([]any{skuTShirt, skuJacket, skuDress}))
	})

	t.Run("CycleErrors", func(t *testing.T) {
		_, err := enumx.BuildTree(selfLoopEnum(0))
		Expect(t, err, Failed())

		_, err = enumx.BuildTree(cycleEnum(0))
		Expect(t, err, Failed())

		// Cycle discovered only while auto-filling ancestors.
		_, err = enumx.BuildTree(tailToCycleEnum(0))
		Expect(t, err, Failed())
	})

	t.Run("NonComparableError", func(t *testing.T) {
		_, err := enumx.BuildTree(nonComparableEnum{})
		Expect(t, err, Failed())
	})

	t.Run("NilTreeSafety", func(t *testing.T) {
		var tree *enumx.Tree
		Expect(t, tree.Roots(), BeNil[[]*enumx.Node]())
		_, ok := tree.Node(channelOnline)
		Expect(t, ok, BeFalse())
		Expect(t, tree.Children(channelOnline), BeNil[[]*enumx.Node]())
		Expect(t, tree.Leaves(channelOnline), BeNil[[]any]())
	})
}
