---
title: リーンのカージナルス
---

このセクションでは、Mathlib がこの章の事実をどのように述べているかを示します。以前と同様に、Lean を実行しなくても読むことができ、テキストで各行の説明が行われます。すべてのリストは Lean 4 と Mathlib でチェックされました。

Mathlib は初期順序数として基数を構築しません。その型 `Cardinal` は等数までのすべての型の型であり、`#α` は型 `α` のクラスです。次に、Mathlib は、各基数が `Cardinal.ord` の初期順序数のサイズであることを証明します。つまり、クラスから順序数へ、つまり順序​​が逆になります。 $\aleph_o$ と $\beth_o$ には `ℵ_ o` と `ℶ_ o`、$\aleph_0$ には `ℵ₀`、最初の順序数 $\omega_o$ には `ω_ o`、$\mathfrak{c}$ には `𝔠` が書き込まれます。各リストでは名前空間 `Cardinal` が開かれるため、短縮名が機能します。

## サイズと比較

```lean
open Cardinal in
example (α β : Type) (f : α → β) (hf : Function.Injective f) : #α ≤ #β :=
  mk_le_of_injective hf

example (α β : Type) (f : α → β) (g : β → α)
    (hf : Function.Injective f) (hg : Function.Injective g) :
    ∃ h : α → β, Function.Bijective h :=
  Function.Embedding.schroeder_bernstein hf hg

open Cardinal in
example (a : Cardinal) : a < 2 ^ a := cantor a
```

最初の例は、@prop:crd-compare のパート 2 の半分です。注入により $|A| \le |B|$ が得られます。 2 つ目はシュレーダー・バーンスタインの定理 @thm:schroeder-bernstein で、反対方向への 2 つの注入と結果として全単射が行われます。 3 番目は、$\kappa < 2^\kappa$ または @sec:crd-exponentiation の形式のカントールの定理です。 Lean では、Mathlib が全体を通して選択公理を前提としているため、`Cardinal` の順序は合計です。

## ハートグスとアレフ

```lean
open Cardinal in
example (α : Type) : ∃ o : Ordinal.{0}, ¬ (o.card ≤ #α) :=
  ⟨(Order.succ #α).ord, by rw [card_ord]; exact not_le.mpr (Order.lt_succ #α)⟩

open Cardinal in
example : ℵ_ 0 = ℵ₀ := aleph_zero

open Cardinal in
example (o₁ o₂ : Ordinal) : ℵ_ o₁ < ℵ_ o₂ ↔ o₁ < o₂ := aleph_lt_aleph

open Cardinal in
example (o : Ordinal) : ℵ_ (o + 1) = Order.succ (ℵ_ o) := (succ_aleph o).symm

open Cardinal Ordinal in
example (o : Ordinal) : (ℵ_ o).ord = ω_ o := ord_aleph o
```

最初の例は、@thm:crd-hartogs のように、`α` に注入されない順序数です。 `Order.succ #α` という用語は、後継基数 $|A|^+$ であり、`.ord` はその最初の順序数です。補題 `card_ord` は、順序数のサイズを $|A|^+$ に戻し、`Order.lt_succ` は $|A| < |A|^+$ を示します。証明では、Mathlib が選択して構築する Mathlib の後継基数を使用します。 @thm:crd-hartogs の証明には選択の余地はありません。次の 3 つの例は、@def:crd-aleph と @prop:crd-alephs のパート 1 であり、後継のケースです。最後は、定義と同様に、$\aleph_o$ の最初の順序数が $\omega_o$ であることを示しています。

## 和と積

```lean
open Cardinal in
example (α β : Type) : #(α ⊕ β) = #α + #β := by simp

open Cardinal in
example (α β : Type) : #(α × β) = #α * #β := by simp

open Cardinal in
example (c : Cardinal) (h : ℵ₀ ≤ c) : c * c = c := mul_eq_self h

open Cardinal in
example (a b : Cardinal) (ha : ℵ₀ ≤ a) (hb : b ≤ a) : a + b = a := by
  rw [add_eq_max ha, max_eq_left hb]

open Cardinal in
example (a b : Cardinal) (ha : ℵ₀ ≤ a) (hb : ℵ₀ ≤ b) : a * b = max a b := mul_eq_max ha hb
```

タイプ `α ⊕ β` は `α` のコピーと `β` のコピーを保持するため、最初の例は @def:crd-sum になります。 2つ目は@def:crd-productです。戦術 `simp` は、Mathlib 補題 `mk_sum` および `mk_prod` を見つけます。 3 番目の例 `mul_eq_self` は @thm:crd-hessenberg です。最後の 2 つは @prop:crd-max です。補題 `add_eq_max` は $a + b = \max(a, b)$ を与え、$b \le a$ の場合、`max_eq_left` は $\max(a, b)$ を $a$ に変換します。

## 権力と連続体

```lean
open Cardinal in
example (α β : Type) : #α ^ #β = #(β → α) := power_def α β

open Cardinal in
example (α : Type) : #(Set α) = 2 ^ #α := mk_set

open Cardinal in
example (a b c : Cardinal) : a ^ (b + c) = a ^ b * a ^ c := power_add a b c

open Cardinal in
example (a b c : Cardinal) : a ^ (b * c) = (a ^ b) ^ c := power_mul

open Cardinal in
example : #ℝ = 𝔠 := mk_real

open Cardinal in
example : ℵ₀ ^ ℵ₀ = 𝔠 := by
  rw [power_self_eq le_rfl]; rfl
```

最初の例は @def:crd-power で、`β` から `α` までの関数があります。 2 番目は $|\mathcal{P}(A)| = 2^{|A|}$ です。`Set α` は `α` のサブセットのタイプです。次の 2 つは、@prop:crd-power-laws のパート 1 とパート 2 です。最後の 2 つは @prop:crd-continuum です。補題 `power_self_eq` は、無限 $\kappa$ に対して $\kappa^\kappa = 2^\kappa$ であることを示しています。目標は $2^{\aleph_0} = \mathfrak{c}$ になり、これは `𝔠` の定義によって成立するため、`rfl` で目標を閉じます。

## 労働組合とベス番号

```lean
open Cardinal in
example {α ι : Type} (f : ι → Set α) : #(⋃ i, f i) ≤ #ι * ⨆ i, #(f i) := mk_iUnion_le f

open Cardinal in
example : ℶ_ 0 = ℵ₀ := beth_zero

open Cardinal in
example (o : Ordinal) : ℶ_ (o + 1) = 2 ^ ℶ_ o := beth_add_one o

open Cardinal in
example : ℶ_ 1 = 𝔠 := by
  rw [← zero_add (1 : Ordinal), beth_add_one, beth_zero, two_power_aleph0]
```

最初の例は @thm:crd-union-bound で、サイズの上限は `⨆ i, #(f i)` です。次の 2 つは、@def:crd-beth のケース 1 と 2 です。最後に、`rw` は $1$ を $0 + 1$ と書き込み、2 つのケースを適用し、$2^{\aleph_0} = \mathfrak{c}$ を示す `two_power_aleph0` で終わります。 Mathlib には $|C(\mathbb{R})| = \mathfrak{c}$、@prop:crd-continuous-functions の補題がなく、これについてはリストを提供しません。
