---
title: リーンのマイルストーン
---

この巻のマイルストーンは、$2^{\aleph_0} \ne \aleph_\omega$ (@cor:cof-continuum-not-aleph-omega) という定理です。これは、前の章の 2 つの結果、つまり無限 $\kappa$ に対する $\kappa \cdot \kappa = \kappa$ (@thm:crd-hessenberg) とケーニッヒの定理 (@thm:cof-konig) に基づいています。 Mathlib は 3 つすべてを証明します。

::: theorem thm:stl-milestone (Mathlib のマイルストーン)
Mathlib は次の 3 つの定理を証明します。

1. 無限基数 $\kappa$、$\kappa \cdot \kappa = \kappa$ ごとに。
2. それぞれの $i \in I$ が $\kappa_i < \mu_i$ の場合は、$\sum_{i \in I} \kappa_i < \prod_{i \in I} \mu_i$ になります。
3. $2^{\aleph_0} \ne \aleph_\omega$。
:::

::: proof
このセクションのリストは証明を示しています。最初の 2 つは Mathlib の定理 `Cardinal.mul_eq_self` と `Cardinal.sum_lt_prod` で、3 番目は以下の定理 `continuum_ne_aleph_omega` です。
:::

::: lean thm:stl-milestone
:::

## 枢機卿とそれ自体との積

```lean
open Cardinal Ordinal

example (κ : Cardinal) (h : ℵ₀ ≤ κ) : κ * κ = κ := mul_eq_self h
example (a b : Cardinal) (ha : ℵ₀ ≤ a) (hb : ℵ₀ ≤ b) : a * b = max a b := mul_eq_max ha hb
example (a b : Cardinal) (ha : ℵ₀ ≤ a) : a + b = max a b := add_eq_max ha
```

最初の例は、@thm:stl-milestone のパート 1 です。 Mathlib は、第 6 章で行ったように、ペアの順序が整った状態でそれを証明します。他の 2 つの例は、その章の結果です (@prop:crd-max)。

## König's theorem

```lean
example {ι : Type} (κ μ : ι → Cardinal) (h : ∀ i, κ i < μ i) :
    Cardinal.sum κ < Cardinal.prod μ := sum_lt_prod κ μ h
example (κ : Cardinal) (h : ℵ₀ ≤ κ) : κ < ((2 : Cardinal) ^ κ).ord.cof :=
  lt_cof_ord_power h one_lt_two
```

最初の例は、@thm:stl-milestone のパート 2 です。 2 番目は、2 のべき乗 (@cor:cof-cof-power) の結果です。つまり、$2^\kappa$ の共終性は $\kappa$ よりも大きくなります。 `cof` は順序数で定義されているため、Mathlib は初期順序数 `(2 ^ κ).ord` の共終性を取得します。

## アレフ・オメガの共終性

```lean
theorem cof_aleph_omega : (ℵ_ ω).ord.cof = ℵ₀ := by
  rw [ord_aleph, cof_omega isSuccLimit_omega0, cof_omega0]
```

@prop:cof-aleph-omegaです。証明は3回書き直されます。まず、`ord_aleph` は、$\aleph_\omega$ の最初の順序数を $\omega_\omega$ に変換します。次に、`cof_omega` は $\operatorname{cf} \omega_\alpha = \operatorname{cf} \alpha$ が限界 $\alpha$ であることを示し、`isSuccLimit_omega0` は $\omega$ が限界であることを示します。最後に、`cof_omega0` は $\operatorname{cf} \omega = \aleph_0$ と言っています。

## 連続体はアレフ・オメガではない

```lean
theorem continuum_ne_aleph_omega : (2 : Cardinal) ^ ℵ₀ ≠ ℵ_ ω := by
  intro h
  have key := lt_cof_ord_power (a := ℵ₀) (b := 2) le_rfl one_lt_two
  rw [h, cof_aleph_omega] at key
  exact lt_irrefl _ key

#print axioms continuum_ne_aleph_omega
```

これは @thm:stl-milestone のパート 3 であり、@fig:stl-milestone-proof はその手順を示しています。その証拠は第 8 章の一行一行です。

::: figure fig:stl-milestone-proof {fig=f3-stl-milestone-proof width=0.75}
$2^{\aleph_0} \ne \aleph_\omega$ を証明する Mathlib 補題の連鎖。各矢印は証明の 1 ステップであり、補題またはそれを与える仮定がラベル付けされています。最後のステップは矛盾に達します。
:::

1. `intro h` は、`h` という名前で $2^{\aleph_0} = \aleph_\omega$ を引き受け、目標 `False` を残します。
2. `have key` の行は、ケーニッヒの定理の必然的な結果を $\kappa = \aleph_0$ に適用します。 $\aleph_0 < \operatorname{cf}(2^{\aleph_0})$ となります。引数 `le_rfl` は $\aleph_0 \le \aleph_0$ を証明し、`one_lt_two` は $1 < 2$ を証明します。
3. `h` による書き換えは $2^{\aleph_0}$ を $\aleph_\omega$ に変換し、`cof_aleph_omega` による書き換えは $\operatorname{cf}(\aleph_\omega)$ を $\aleph_0$ に変換します。現在、`key` は $\aleph_0 < \aleph_0$ と言います。
4. `lt_irrefl` は、自分自身より小さい枢機卿は存在しないと言い、これで目標は終わります。

最後の行では、証明でどの公理が使用されるかを尋ねます。 Lean リストには、`propext`、`Classical.choice`、および `Quot.sound` が含まれます。第 8 章の証明がケーニッヒの定理によって行われたように、証明には選択が使用されます。

::: check chk:stl-milestone
1. `continuum_ne_aleph_omega` の `intro h` の後の目標は何ですか?
2. $\aleph_\omega$ を $\aleph_{\omega_1}$ に置き換えた場合、証明のどの補題が変わりますか?また証明には代わりに何が必要になりますか?
3. `cof_aleph_omega` の証明に $\omega$ が極限であるという事実が必要なのはなぜですか?
:::
