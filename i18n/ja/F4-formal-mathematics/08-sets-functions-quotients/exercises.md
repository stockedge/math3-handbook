---
title: 演習
---

::: exercise exr:sfq-membership {level=1 lean=true}
各ステートメントを 2 回証明します。1 回目は用語または `intro` で、もう 1 回はそれらが機能する `decide` または `simp` で証明します。

```text
example : (6 : ℕ) ∈ {x : ℕ | x % 3 = 0} := sorry
example : (7 : ℕ) ∉ {x : ℕ | x % 2 = 0} := sorry
example : {x : ℕ | x < 3} ⊆ {x : ℕ | x < 5} := sorry
```
:::

::: exercise exr:sfq-set-identities {level=1 lean=true}
セット `s t : Set α` の場合、`simp` を使用せずに、`ext` および `rintro` を使用して `s ∩ (s ∪ t) = s` を証明します。次に、`(s ∩ t)ᶜ = sᶜ ∪ tᶜ` と `s \ t = s ∩ tᶜ` を何らかの方法で証明します。
:::

::: exercise exr:sfq-finset-eval {level=1 lean=true}
各行に何が出力されるか推測してください。次に、実行して比較します。

```text
#eval ({5, 1, 5, 2} : Finset ℕ)
#eval ({5, 1, 5, 2} : Finset ℕ).card
#eval (Finset.range 6).filter (fun n => n % 2 = 1)
#eval ∑ i ∈ Finset.range 4, i ^ 2
#eval (Finset.univ : Finset (Fin 3))
```
:::

::: exercise exr:sfq-image-laws {level=2 lean=true}
@thm:sfq-image-preimage、`f '' (s₁ ∩ s₂) ⊆ f '' s₁ ∩ f '' s₂` のパート 5 を証明します。次に、`f '' s ⊆ t ↔ s ⊆ f ⁻¹' t` を証明し、Mathlib でその名前を見つけます。
:::

::: exercise exr:sfq-interval-images {level=2 lean=true}
`(fun x : ℝ => x + 1) '' Set.Icc 0 1 = Set.Icc 1 2`を証明してください。次に、`(fun x : ℝ => x ^ 2) '' Set.Icc (-1) 1 = Set.Icc 0 1`を証明します。 2 番目の場合、`y` の入力は `Real.sqrt y` であり、`Real.sq_sqrt`、`Real.sqrt_nonneg`、および `Real.sqrt_le_one` が必要です。
:::

::: exercise exr:sfq-comp-injective {level=2 lean=true}
F1 の @prop:comp-surjective をLeanで証明します。全射の合成は全射です。次に、`g ∘ f` が単射であるときに `f` が単射であることを証明し、`g ∘ f` が単射であり、`g` が単射ではない例を言葉で示します。
:::

::: exercise exr:sfq-bool-equiv {level=2 lean=true}
`false` を `0` に送信し、`true` を `1` に送信する等価 `F4.boolFin : Bool ≃ Fin 2` を構築します。 `left_inv` をブールの場合によって証明し、`right_inv` を `fin_cases` で証明します。 `F4.boolFin true` と `F4.boolFin.symm 0` を `#eval` で確認します。
:::

::: exercise exr:sfq-odd-sum {level=2 lean=true}
`n` の帰納法で `∑ i ∈ Finset.range n, (2 * i + 1) = n ^ 2` を証明します。
:::

::: exercise exr:sfq-finite-set {level=2 lean=true}
集合 `{n : ℕ | n ^ 2 < 50}` が有限であることを証明します。最初にそれが `{n : ℕ | n < 8}` のサブセットであることを示し、次に `Set.Finite.subset` を `Set.finite_lt_nat` とともに使用します。
:::

::: exercise exr:sfq-subtype-injon {level=2 lean=true}
`Set.InjOn (fun x : ℝ => x ^ 2) {x | x ≤ 0}` と `Set.MapsTo (fun x : ℝ => x ^ 2) {x | x ≤ 0} {x | 0 ≤ x}` を証明します。次に、新しい証明がなければ、最初のステートメントがセクション 8.5 の例に従わない理由を説明してください。
:::

::: exercise exr:sfq-propext {level=2 lean=true}
`p : Prop` に対する `(p ∨ False) = p` を `propext` で証明し、もう一度 `simp` で証明します。各証明がどの公理を使用しているかを `#print axioms` で確認してください。
:::

::: exercise exr:sfq-mod-add {level=3 lean=true}
8.6項の定義に従い、`F4.Mod.add`、`F4.Mod.mul`を`Quotient.lift₂`で定義します。 `Int.ModEq.add` と `Int.ModEq.mul` で適切に定義されていることを証明します。次に、`F4.Mod.add (F4.Mod.mk 5 3) (F4.Mod.mk 5 4) = F4.Mod.mk 5 2` と `F4.Mod.mul (F4.Mod.mk 5 3) (F4.Mod.mk 5 4) = F4.Mod.mk 5 2` を証明します。
:::

::: exercise exr:sfq-frac-add {level=3 lean=true}
8.6 節の定義を用いて、`F4.Q` に対する加算 `F4.Q.add` をルール $\frac{a}{b} + \frac{c}{d} = \frac{ad + cb}{bd}$ で定義し、それが適切に定義されていることを証明します。この証明を F1 の @prop:rat-pair-field-ops のパート 1 の証明と比較してください。
:::

::: exercise exr:sfq-pigeonhole {level=3 lean=true}
(a) `s : Finset ℕ` の要素が 6 つであるとします。 `(5 : ℤ) ∣ (x : ℤ) - y`で`s`の中に`x ≠ y`があることを証明してください。 (b) 5 つの要素では不十分であることを示します。`Finset.range 5` の 2 つの異なる要素が 5 を法とする同じ剰余を持たないことを証明します。
:::

::: exercise exr:sfq-parity-equiv {level=3 lean=true}
セクション 8.6 の定義を使用して、等価性 `F4.Mod 2 ≃ Bool` を構築します。 `Bool` へのマップは `fun a => decide (a % 2 = 1)` のリフトであり、逆により `false` が `0` のクラスに送信され、`true` が `1` のクラスに送信されます。 `left_inv` には `Quotient.ind` および `Int.emod_two_eq_zero_or_one` を使用します。
:::

::: exercise exr:sfq-multiset-sum {level=3 lean=true}
(a) マルチセットの要素数 `F4.mlen : Multiset ℕ → ℕ` を `List.length` のリフトとして定義し、`F4.mlen [3, 1, 4] = 3` を証明します。 (b) 最初のエントリ `List.head?` がマルチセット上で適切に定義されていないことを示します。互いに順列であり、異なる最初のエントリを持つ 2 つのリストを与えます。
:::

::: exercise exr:sfq-funext {level=4 source=avigad2024tpil lean=true}
@prop:sfq-funext-from-quot の証明に続き、Leanにおける `Quot.sound` からの関数拡張性を証明します。 `α : Type` および `β : α → Type` の `f g : (x : α) → β x` に対して `F4.funext'` として記述し、`funext` または戦術 `funext` を使用しないでください。証明が `Quot.sound` のみを使用していることを `#print axioms` で確認してください。
:::

::: exercise exr:sfq-cantor {level=4 source=mathlib2020 lean=true}
型の F1 の @thm:cantor-power-set を証明します。関数はありません。 `f : α → Set α` は全射です。 `{a | a ∉ f a}`をセットしてご使用ください。次に、Mathlib で定理を見つけて、その定理を自分の定理と比較します。
:::
