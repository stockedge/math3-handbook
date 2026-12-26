---
title: Lean のフィルターとクラブ
---

Mathlib にはフィルター、ウルトラフィルター、クラブ、固定セットがあり、Fodor の補題を証明します。その定義は、知っておく必要がある 2 つの点で私たちの定義とは異なります。このセクションでは、Mathlib の章のステートメントを示します。すべてのリストは Lean 4 と Mathlib でチェックされました。

## フィルター

用語 `F : Filter α` は、`Set.univ` を含み、スーパーセットと交差の下で閉じられる `α` タイプのセットのファミリーです。 Mathlib は `∅ ∉ F` を要求しません。すべてのセットのファミリーはフィルターであり、フィルター上の次数の最小要素 `⊥` です。クラス `F.NeBot` は、@def:club-filter のプロパティ 2 である `F ≠ ⊥` を示します。順序は逆です。`F ≤ G` は、`G` の各メンバーが `F` のメンバーであることを意味するため、より小さいフィルターにはより多くのメンバーが含まれます。

```lean
example (S : Set ℕ) : S ∈ Filter.principal S := Filter.mem_principal_self S

example (A : Set ℕ) : A ∈ (Filter.cofinite : Filter ℕ) ↔ Aᶜ.Finite :=
  Filter.mem_cofinite

example (F : Filter ℕ) (A B : Set ℕ) (hA : A ∈ F) (hB : B ∈ F) : A ∩ B ∈ F :=
  Filter.inter_mem hA hB

example (F : Filter ℕ) (A B : Set ℕ) (hA : A ∈ F) (h : A ⊆ B) : B ∈ F :=
  Filter.mem_of_superset hA h
```

`Filter.principal S` は @def:club-principal の主要フィルター $\langle S \rangle$ であり、最初の例では $S$ が含まれていることが示されています。 `Filter.cofinite` は @def:club-frechet のフレシェ フィルターであり、`Aᶜ` は `A` を補うものです。最後の 2 つの例は、@def:club-filter のプロパティ 4 と 3 です。

## ウルトラフィルター

```lean
example (U : Ultrafilter ℕ) (A : Set ℕ) : A ∈ U ∨ Aᶜ ∈ U :=
  Ultrafilter.mem_or_compl_mem U A

example (U : Ultrafilter (Fin 5)) : ∃ a, U = pure a :=
  Ultrafilter.eq_pure_of_finite U

example (F : Filter ℕ) [F.NeBot] : ∃ U : Ultrafilter ℕ, ↑U ≤ F :=
  Ultrafilter.exists_le F

example (F : Filter ℕ) [F.NeBot] : ↑(Ultrafilter.of F) ≤ F :=
  Ultrafilter.of_le F

example (A : Set ℕ) (h : A.Finite) : A ∉ Filter.hyperfilter ℕ :=
  Filter.notMem_hyperfilter_of_finite h
```

`Ultrafilter α` は、Mathlib の次数では最小であるため、我々の次数では最大である `NeBot` を持つフィルターです。最初の例は @def:club-ultrafilter です。 2 つ目は、5 点のセット `Fin 5` の @prop:club-finite-principal です。`pure a` は、`a` の主要な限外フィルターです。 3番目は@thm:club-ultrafilter-existsです。順序が逆なので、`↑U ≤ F` は、`U` に `F` の各メンバーが含まれることを示します。 `Ultrafilter.of F` は、`Classical.choice` で選択されたそのような限外フィルターの 1 つを指定します。 `Filter.hyperfilter ℕ` は `Ultrafilter.of` の有限フィルターです。つまり、有限集合を含まない `ℕ` の非主限外フィルターです。

## クラブとステーショナリーセット

Mathlib は、空ではない各セットが最小要素 (クラス `WellFoundedLT α`) を持つ線形順序型 `α` のクラブを記述します。私たちの $\kappa$ は、$\kappa$ の下の順序数の型です。 `IsClub s` は、`s` が共同最終であること、つまり無制限で閉じていることを要求します。`α` に最高値を持つ `s` の各有向サブセットは、`s` にその最高値を持ちます。仮説 `Order.cof α ≠ ℵ₀` は $\operatorname{cf} \kappa > \omega$ を置き換えます。 `IsStationary s` は、`s` が各クラブを満たしていることを示します。

```lean
example {α : Type} [LinearOrder α] [WellFoundedLT α] (s t : Set α)
    (h : Order.cof α ≠ Cardinal.aleph0) (hs : IsClub s) (ht : IsClub t) :
    IsClub (s ∩ t) :=
  IsClub.inter h hs ht

example {α : Type} [LinearOrder α] [WellFoundedLT α] (f : α → α)
    (hf : Order.IsNormal f) : IsClub (Set.range f) :=
  hf.isClub_range

example {α : Type} [LinearOrder α] [WellFoundedLT α] (f : α → α)
    (h : Order.cof α ≠ Cardinal.aleph0) (hf : Order.IsNormal f) :
    IsClub (Function.fixedPoints f) :=
  Order.IsNormal.isClub_fixedPoints h hf

example {α : Type} [LinearOrder α] [WellFoundedLT α] [Nonempty α] (s : Set α)
    (h : Order.cof α ≠ Cardinal.aleph0) (hs : IsClub s) : IsStationary s :=
  hs.isStationary h
```

最初の例は、@thm:club-club-filter の 2 つのクラブのケースです。 Mathlib には、`Order.cof α` クラブよりも少ないクラブに対して `IsClub.sInter` もあります。 2 番目と 3 番目は @prop:club-fixed-points です。`Order.IsNormal f` は `f` が正常であると言い、`Function.fixedPoints f` はその固定点のセットです。最後の例は、各クラブが静止していることを示しています。

## Fodor's lemma

```lean
example {α : Type} [LinearOrder α] [WellFoundedLT α] [IsRegularCardinalOrder α]
    (s : Set α) (f : α → α) (hcof : Order.cof α ≠ Cardinal.aleph0)
    (hs : IsStationary s) (hf : ∀ x ∈ s, f x < x) :
    ∃ a, IsStationary (s ∩ f ⁻¹' {a}) :=
  exists_isStationary_preimage_singleton hcof hs hf
```

@thm:club-fodorです。クラス `IsRegularCardinalOrder α` は、`α` の順序タイプが通常の基数であることを示し、クラス `hcof` は、$\aleph_0$ ではないことを示します。仮説 `hf` は、`f` が `s` に対して回帰的であり、`s ∩ f ⁻¹' {a}` が `f` が `a` に送信する `s` のポイントのセットであることを示しています。 Mathlib は、各 `x ∈ s` に対して `f x < x` を要求します。この場合、`s` には `α` の最小点を含めることはできないため、条件 $\alpha > 0$ は必要ありません。 Mathlib には @thm:club-ulam のステートメントはありません。
