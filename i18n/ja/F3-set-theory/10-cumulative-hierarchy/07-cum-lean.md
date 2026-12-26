---
title: Lean の階層
---

Mathlib は、第 11 章で説明されている ZFC のモデル `ZFSet` 内に累積階層を構築します。ステージ $V_\alpha$ は `ZFSet.vonNeumann α` で、表記は `V_ α` で、セットのランクは `ZFSet.rank` です。すべてのリストは Lean 4 と Mathlib でチェックされました。

## ステージ

```lean
example : V_ 0 = ∅ := ZFSet.vonNeumann_zero

example (o : Ordinal) : V_ (o + 1) = ZFSet.powerset (V_ o) := ZFSet.vonNeumann_add_one o

example (o : Ordinal) (h : IsSuccPrelimit o) : V_ o = ⋃ a : Set.Iio o, V_ a.1 :=
  ZFSet.vonNeumann_of_isSuccPrelimit h

example (o : Ordinal) : (V_ o).IsTransitive := ZFSet.isTransitive_vonNeumann o

example (a b : Ordinal) (h : a ≤ b) : V_ a ⊆ V_ b := ZFSet.vonNeumann_subset_of_le h
```

最初の 3 つの例は、@eq:cum-stages の 3 つのケースです。 Mathlib は、`o` と `IsSuccPrelimit o` ($0$ を含む) のそれぞれの極限ケースを示します。最後の 2 つは、@prop:cum-stage-transitive のパート 1 と 2 です。

## ランク

```lean
example (x : ZFSet) (o : Ordinal) : x ⊆ V_ o ↔ ZFSet.rank x ≤ o := ZFSet.subset_vonNeumann

example (x : ZFSet) (o : Ordinal) : x ∈ V_ o ↔ ZFSet.rank x < o := ZFSet.mem_vonNeumann

example (x : ZFSet) : ∃ o, x ∈ V_ o := ZFSet.exists_mem_vonNeumann x

example (x : ZFSet) : ZFSet.rank (ZFSet.powerset x) = succ (ZFSet.rank x) := ZFSet.rank_powerset x

example (x y : ZFSet) (h : y ∈ x) : ZFSet.rank y < ZFSet.rank x := ZFSet.rank_lt_of_mem h
```

Mathlib は、$\in$ 再帰によって `ZFSet.rank` を @prop:cum-rank-properties、パート 3 として定義します。最初の例は、@def:cum-rank が同じランクを与えることを示しています。 2 つ目は @prop:cum-rank-properties のパート 1、3 つ目は @thm:cum-foundation-hierarchy です。 4 番目の例は @exr:cum-rank-powerset です。

## 基礎と∈誘導

```lean
example (x : ZFSet) (h : x ≠ ∅) : ∃ y ∈ x, x ∩ y = ∅ := ZFSet.regularity x h

example (p : ZFSet → Prop) (h : ∀ x, (∀ y ∈ x, p y) → p x) (x : ZFSet) : p x :=
  ZFSet.inductionOn x h

example (x : ZFSet) : x ∉ x := fun h => lt_irrefl _ (ZFSet.rank_lt_of_mem h)
```

`ZFSet.regularity` は基礎の公理、モデル `ZFSet` に関する定理です。 `ZFSet.inductionOn` は、述語 `p` の @thm:cum-epsilon-induction です。最後の例は @ex:cum-no-cycles で、1 行のランクで証明されています。

## アクセスできない枢機卿

```lean
example (κ : Cardinal) : κ.IsInaccessible ↔ ℵ₀ < κ ∧ κ.IsRegular ∧ κ.IsStrongLimit :=
  Cardinal.isInaccessible_def

example (κ : Cardinal) (h : κ.IsInaccessible) (μ : Cardinal) (hμ : μ < κ) : 2 ^ μ < κ :=
  h.isStrongLimit.isStrongPrelimit hμ

example (κ : Cardinal.{0}) (h : κ.IsInaccessible) : ZFSet.card (V_ κ.ord) = κ := by
  rw [ZFSet.card_vonNeumann, h.preBeth_ord]

example : Cardinal.IsInaccessible Cardinal.univ.{0, 1} := Cardinal.IsInaccessible.univ
```

最初の例は @def:cum-inaccessible です。 3 番目はセクション 10.5 と同様に $|V_\kappa| = \kappa$ を計算します。 `κ.ord` は、$\kappa$ の最初の順序数です。最後の例は、Lean の機能を示しています。枢機卿 `Cardinal.univ.{0, 1}` は、宇宙 `Type 0` のすべての枢機卿のタイプのサイズです。それは次の宇宙に住んでおり、そこにはアクセスできません。したがって、Leanの宇宙はセクション 10.5 のアクセスできない枢機卿の役割を果たします。第 11 章ではこの点に戻ります。

鏡映原理は定理のスキーマであり、式ごとに 1 つずつありますが、Mathlib にはそれが記載されていません。 F2 が 1 次ロジックに与えるように、ステートメントには、`V_ o` の式のタイプと真理の定義が必要です。
