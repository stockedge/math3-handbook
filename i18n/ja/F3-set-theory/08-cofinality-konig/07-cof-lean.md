---
title: リーンにおけるコファイナリティ
---

Mathlib は、順序数、規則的および強極限基数の共終性を定義し、ケーニッヒの定理とその帰結を証明します。このセクションは Mathlib での章の結果を述べ、5 行の @cor:cof-continuum-not-aleph-omega の証明で終わります。すべてのリストは Lean 4 と Mathlib でチェックされました。

## 順順序数の共終性

```lean
open Cardinal Ordinal

example : Ordinal.cof 0 = 0 := cof_zero
example (α : Ordinal) : (α + 1).cof = 1 := cof_add_one α
example : Ordinal.cof ω = ℵ₀ := cof_omega0
example (α : Ordinal) : α.cof ≤ α.card := cof_le_card α

theorem cof_aleph_omega : (ℵ_ ω).ord.cof = ℵ₀ := by
  rw [ord_aleph, cof_omega isSuccLimit_omega0, cof_omega0]
```

Mathlib では、`Ordinal.cof α` は順序数ではなく基数です。これは、`α` の共最終サブセットの最小サイズです。それは、@prop:cof-cof-cof による @def:cof-cofinality と同じことです。 4 つの例は、$0$、後継者と $\omega$、およびバインドされた $\operatorname{cf} \alpha \le |\alpha|$ のコファイナリティを示します。定理では、`ord_aleph` は `(ℵ_ ω).ord` を初期順序数 $\omega_\omega$ に変換し、`cof_omega` は極限 $\alpha$ に対して $\operatorname{cf} \omega_\alpha = \operatorname{cf} \alpha$ を示します。 @prop:cof-aleph-omegaです。

## レギュラーカージナルス

```lean
open Cardinal

example : Cardinal.IsRegular ℵ₀ := isRegular_aleph0
example : (ℵ_ 1).IsRegular := isRegular_aleph_one
example (κ : Cardinal) (h : ℵ₀ ≤ κ) : (Order.succ κ).IsRegular :=
  isRegular_succ h
```

`Cardinal.IsRegular κ` は、@def:cof-regular のように、$\kappa$ が無限で、$\kappa \le \operatorname{cf} \kappa$ であることを示します。 3 番目の例は @thm:cof-successor-regular です。`Order.succ κ` は、$\kappa$ より上の最も低い基数であり、後続の基数 $\kappa^+$ です。

## König's theorem

```lean
open Cardinal

example {ι : Type} (κ μ : ι → Cardinal) (h : ∀ i, κ i < μ i) :
    Cardinal.sum κ < Cardinal.prod μ :=
  sum_lt_prod κ μ h

example (κ : Cardinal) : κ < 2 ^ κ := cantor κ
```

最初の例は @thm:cof-konig で、`Cardinal.sum` と `Cardinal.prod` は基数の族 (@def:crd-family-sum) の和と積です。 2 つ目はカントールの定理で、@prop:cof-cantor-special はケーニッヒの定理から導き出します。

## 当然の結果

```lean
open Cardinal

example (κ : Cardinal) (h : ℵ₀ ≤ κ) : κ < κ ^ κ.ord.cof :=
  lt_power_cof_ord h

example (κ : Cardinal) (h : ℵ₀ ≤ κ) : κ < ((2 : Cardinal) ^ κ).ord.cof :=
  lt_cof_ord_power h one_lt_two
```

最初の例は @thm:cof-power-cof です。 `cof` は順序数で定義されているため、Mathlib は初期順序数 `κ.ord` の共終性を取得します。 2 番目は、$2^\kappa$ に対する @cor:cof-cof-power です。$2^\kappa$ の共ファイナリティは、$\kappa$ よりも大きくなります。

## 連続体はアレフ・オメガではない

```lean
open Cardinal

theorem continuum_ne_aleph_omega : (2 : Cardinal) ^ ℵ₀ ≠ ℵ_ ω := by
  intro h
  have key := lt_cof_ord_power (a := ℵ₀) (b := 2) le_rfl one_lt_two
  rw [h, cof_aleph_omega] at key
  exact lt_irrefl _ key
```

これは @cor:cof-continuum-not-aleph-omega であり、その証拠はセクション 8.4 のものです。 $2^{\aleph_0} = \aleph_\omega$ と仮定します。ケーニッヒの定理の帰結により、$\aleph_0 < \operatorname{cf} 2^{\aleph_0}$ が得られます。最初のリストの定理 `cof_aleph_omega` により、書き換えにより右側が $\operatorname{cf} \aleph_\omega$ に変換され、次に $\aleph_0$ に変換されます。つまり、$\aleph_0 < \aleph_0$ ですが、これは誤りです。
