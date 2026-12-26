---
title: 無駄のない選択
---

Leanは ZF とは異なる基盤であり、選択は異なる方法でそれに加わります。 Lean のロジックには、型が空ではないことの証明を取得し、その要素を返す公理 `Classical.choice` があります。 Mathlib はそれを自由に使用します。したがって、Mathlib では、@thm:cho-equivalence の各ステートメントは定理であり、等価性には述べる内容がありません。Mathlib では、選択の余地なく理論に対する等価性を証明することはできません。このセクションでは、Mathlib がこの章の事実をどのように述べているかを示します。すべてのリストは Lean 4 と Mathlib でチェックされました。

## 選択関数と右逆関数

```lean
example (ι α : Type) (A : ι → Set α) (h : ∀ i, (A i).Nonempty) :
    ∃ f : ι → α, ∀ i, f i ∈ A i :=
  ⟨fun i => (h i).some, fun i => (h i).some_mem⟩

example (α β : Type) (f : α → β) (hf : Function.Surjective f) :
    ∃ g : β → α, ∀ b, f (g b) = b :=
  ⟨Function.surjInv hf, Function.rightInverse_surjInv hf⟩
```

最初の例は、`ι` によってインデックス付けされたファミリーの @prop:cho-forms のパート 1 です。 `(h i).some` という用語は、`Classical.choice` で選択された `A i` の要素であり、`(h i).some_mem` は、それが `A i` にあると述べています。 2 番目はパート 3 です。`Function.surjInv` は、同じ公理から構築された全射の右逆行列です。

## ゾーンの補題

```lean
example (α : Type) [PartialOrder α]
    (h : ∀ c : Set α, IsChain (· ≤ ·) c → BddAbove c) :
    ∃ m : α, IsMax m :=
  zorn_le h

example (α : Type) (S : Set (Set α))
    (h : ∀ c ⊆ S, IsChain (· ⊆ ·) c → ∃ ub ∈ S, ∀ s ∈ c, s ⊆ ub) :
    ∃ m, Maximal (· ∈ S) m :=
  zorn_subset S h
```

最初の例は @thm:cho-zorn です。 `IsChain (· ≤ ·) c` は $c$ がチェーンであることを示し、`BddAbove c` は上限があることを示し、`IsMax m` は $m$ が最大であることを示します。 2 番目は、セクション 7.4 と 7.5 で使用されるセットのファミリーの形式です。 $S$ のメンバーの各チェーンに $S$ の上限がある場合、$S$ には最大メンバーがあります。

## 適切な順序と比較可能性

```lean
example (α : Type) : IsWellOrder α WellOrderingRel := inferInstance

example (α β : Type) : Nonempty (α ↪ β) ∨ Nonempty (β ↪ α) :=
  Function.Embedding.total α β
```

`WellOrderingRel` は各タイプで適切な順序であるため、最初の例は @thm:cho-well-ordering です。 2 番目の例は、@thm:cho-equivalence のパート 4 です。`α ↪ β` は、`α` から `β` への注入のタイプです。

## 線形拡張と可算結合

```lean
example (α : Type) (r : α → α → Prop) [IsPartialOrder α r] :
    ∃ s : α → α → Prop, IsLinearOrder α s ∧ r ≤ s :=
  extend_partialOrder r

example (α : Type) (A : ℕ → Set α) (h : ∀ n, (A n).Countable) :
    (⋃ n, A n).Countable :=
  Set.countable_iUnion h
```

最初の例は @thm:cho-szpilrajn です。`extend_partialOrder` は、`r` を含む合計順序 `s` を与えます。ここで、`r ≤ s` は、`r` の各ペアが `s` のペアであることを示します。 2番目は@prop:cho-countable-unionです。 Mathlib は完全選択で証明するため、証明に必要な弱い公理は示されません。
