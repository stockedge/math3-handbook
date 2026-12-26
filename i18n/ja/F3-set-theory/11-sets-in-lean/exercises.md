---
title: 演習
---

各演習は、記入する場所に `sorry` が含まれるLeanの一部です。ソリューションは、`open Cardinal Ordinal` を先頭に Lean 4 と Mathlib でコンパイルされます。

::: exercise exr:stl-read {level=1 lean=true compute=true}
それぞれのLeanステートメントを言葉で述べ、それがこの巻の定理に名前を付けてください。

```lean
example (α : Type) (A B : Set α) : A ∩ B ⊆ A := Set.inter_subset_left
example : #(Set ℕ) = 2 ^ ℵ₀ := by rw [mk_set, mk_nat]
example : ∀ c : Cardinal, c < 2 ^ c := cantor
```
:::

::: lean exr:stl-read
:::

::: exercise exr:stl-names {level=1 lean=true compute=true}
各結果の Mathlib 名を見つけて、各 `sorry` をその名前に置き換えます。第 3 章、第 6 章、および第 8 章の「Lean」セクションを使用するか、F1、第 12 章のような Mathlib の検索を使用してください。

```lean
example (c : Cardinal) : c < 2 ^ c := sorry
example (α β : Type) (f : α → β) (g : β → α)
    (hf : Function.Injective f) (hg : Function.Injective g) :
    ∃ h : α → β, Function.Bijective h := sorry
example (κ : Cardinal) (h : ℵ₀ ≤ κ) : κ * κ = κ := sorry
example : ¬ Small.{0} Ordinal.{0} := sorry
```
:::

::: lean exr:stl-names
:::

::: exercise exr:stl-set-ops {level=1 lean=true compute=true}
セットビルダー表記を使用して、$\mathbb{N}$ の $3$ の倍数のセット `threes` を定義します。次に、`evens'` が偶数のセットである 3 つのステートメントを証明します。

```lean
def threes : Set ℕ := sorry
def evens' : Set ℕ := {n | n % 2 = 0}
example : 6 ∈ evens' ∩ threes := sorry
example : 4 ∉ evens' ∩ threes := sorry
example : 3 ∈ evens' ∪ threes := sorry
```
:::

::: lean exr:stl-set-ops
:::

::: exercise exr:stl-card-bool {level=1 lean=true compute=true}
`Bool` には基数 $2$ があり、`Fin 2` と `Bool` には同じ基数があることを証明します。 2 番目の場合は、Mathlib で等価性を見つけます。

```lean
example : #Bool = 2 := sorry
example : #(Fin 2) = #Bool := sorry
```
:::

::: lean exr:stl-card-bool
:::

::: exercise exr:stl-set-ext {level=2 lean=true compute=true}
`ext` と `simp` を使用して、分配法則とド モルガンの法則の 1 つを証明します。 `simp` が純粋なロジックでゴールを残す場合、`tauto` はゴールを閉じます。

```lean
example {α : Type} (A B C : Set α) : A ∩ (B ∪ C) = (A ∩ B) ∪ (A ∩ C) := by
  sorry
example {α : Type} (A B : Set α) : (A ∪ B)ᶜ = Aᶜ ∩ Bᶜ := by
  sorry
```
:::

::: lean exr:stl-set-ext
:::

::: exercise exr:stl-set-diff {level=2 lean=true compute=true}
集合の違いに関する 2 つの事実を証明します。1 つ目は項、2 つ目は `ext` です。

```lean
example {α : Type} (A B : Set α) : A \ B ⊆ A := sorry
example {α : Type} (A B : Set α) : (A \ B) ∩ B = ∅ := by
  sorry
```
:::

::: lean exr:stl-set-diff
:::

::: exercise exr:stl-card-fin {level=2 lean=true compute=true}
`Fin n` に基数として $n$ メンバーがあることを証明し、`Fin 3 × Fin 4` の基数を計算します。

```lean
example (n : ℕ) : #(Fin n) = n := sorry
example : #(Fin 3 × Fin 4) = 12 := sorry
```
:::

::: lean exr:stl-card-fin
:::

::: exercise exr:stl-aleph0 {level=2 lean=true compute=true}
Mathlib を使用して $\aleph_0 + \aleph_0 = \aleph_0$ と $\aleph_0 \cdot \aleph_0 = \aleph_0$ を証明します。 2 番目の証明を 2 つ挙げてください。1 つは $\aleph_0$ に関する補題を使用し、もう 1 つは @thm:stl-milestone のパート 1 を使用します。

```lean
example : ℵ₀ + ℵ₀ = ℵ₀ := sorry
example : ℵ₀ * ℵ₀ = ℵ₀ := sorry
example : ℵ₀ * ℵ₀ = ℵ₀ := sorry
```
:::

::: lean exr:stl-aleph0
:::

::: exercise exr:stl-card-set-nat {level=2 lean=true compute=true}
$\#\mathcal{P}(\mathbb{N}) = 2^{\aleph_0}$ と $\mathbb{N}$ がその累乗セットよりも小さいことを証明します。

```lean
example : #(Set ℕ) = 2 ^ ℵ₀ := sorry
example : #ℕ < #(Set ℕ) := sorry
```
:::

::: lean exr:stl-card-set-nat
:::

::: exercise exr:stl-continuum-omega-omega {level=3 lean=true compute=true}
$2^{\aleph_0} \ne \aleph_{\omega + \omega}$ を証明してください。まず $\aleph_{\omega + \omega}$ の共終性を計算し、次に `continuum_ne_aleph_omega` の証明に従います。補題 `Ordinal.cof_add` が役に立つかもしれません。

```lean
theorem cof_aleph_omega_add : (ℵ_ (ω + ω)).ord.cof = ℵ₀ := by
  sorry
example : (2 : Cardinal) ^ ℵ₀ ≠ ℵ_ (ω + ω) := by
  sorry
```
:::

::: lean exr:stl-continuum-omega-omega
:::

::: exercise exr:stl-omega-transitive {level=3 lean=true compute=true}
`ZFSet.omega` が推移的であることを証明します。 Mathlib は、これをプリセット `PSet.omega` のクラスとして定義します。そのインデックス `n` のメンバーは `PSet.ofNat n` であり、`PSet.ofNat (n + 1) = insert (PSet.ofNat n) (PSet.ofNat n)` です。まず、`n` で帰納法によって補題を証明します。

```lean
theorem mem_ofNat_mem_omega (n : ℕ) (z : ZFSet) (hz : z ∈ ZFSet.mk (PSet.ofNat n)) :
    z ∈ ZFSet.omega := by
  sorry
example : ZFSet.omega.IsTransitive := by
  sorry
```
:::

::: lean exr:stl-omega-transitive
:::

::: exercise exr:stl-not-small {level=3 lean=true compute=true}
`Ordinal.{0}` が小さくないこと、およびそれに相当する `Type 0` の型がないことを証明します。 2 番目のステートメントが第 3 章のブラリとフォルティのパラドックスである理由を説明してください。

```lean
example : ¬ Small.{0} Ordinal.{0} := sorry
example : ¬ ∃ α : Type, Nonempty (Ordinal.{0} ≃ α) := by
  sorry
```
:::

::: lean exr:stl-not-small
:::

::: exercise exr:stl-pset-equal {level=3 lean=true compute=true}
プリセット `PSet.mk Bool (fun _ => ∅)` には 2 つの子があります。 `ZFSet` $\{\emptyset\}$ に拡張性が与えられることを証明します。

```lean
example : ZFSet.mk (PSet.mk Bool (fun _ => ∅)) = {∅} := by
  sorry
```
:::

::: lean exr:stl-pset-equal
:::

::: exercise exr:stl-axioms {level=4 source=mathlib2020 lean=true compute=true}
Mathlib の論文で Lean とそのロジックの説明を読んでください。次に、以下の定理と、本書のLeanセクションから選択した 2 つの定理に対して `#print axioms` を実行します。 `Classical.choice` を使用しているのはどれですか?使用している場合は、証明でそれが使用されている場所を見つけてください。

```lean
theorem pow_example : (2 : Cardinal) ^ ℵ₀ ≠ ℵ₀ := (cantor ℵ₀).ne'
#print axioms pow_example
```
:::

::: lean exr:stl-axioms
:::

::: exercise exr:stl-ch-formal {level=4 source=han2020 lean=true compute=true}
`Cardinal.{0}` の連続体仮説は、Leanのステートメントです。定義として書いて2行目を確認します。次に、連続体仮説の独立性の正式な証明に関するハンとヴァン ドールンの論文を読んでください。その結果が以下のステートメント `CH` に関するものではなく、一次論理の理論としての ZFC に関するものである理由を説明してください。

```lean
def CH : Prop := (2 : Cardinal.{0}) ^ ℵ₀ = ℵ_ 1
example : CH ↔ (2 : Cardinal.{0}) ^ ℵ₀ = ℵ_ 1 := Iff.rfl
```
:::

::: lean exr:stl-ch-formal
:::
