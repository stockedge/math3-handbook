---
title: リーンでの序数演算
---

このセクションでは、Mathlib がこの章の算術をどのように記述するかを示します。 F1 と同様に、Lean を実行しなくても読むことができ、テキストで各行の説明が表示されます。すべてのリストは Lean 4 と Mathlib でチェックされました。

Mathlib の順序数は、@sec:wo-lean のように、同型写像までの整数です。 Mathlib では、@def:oar-ordered-sum と @def:oar-ordered-product の次数の型として和と積を定義し、定理として @def:oar-addition と @def:oar-multiplication の漸化式を証明します。したがって、順序画像から再帰まで、順序が逆になります。 Mathlib は、$\omega$ を `ω` (`Ordinal.omega0` の表記法) として書き込みます。これは、`open Ordinal in` 行で使用可能になります。

## 追加

```lean
open Ordinal in
example {α β : Type} (r : α → α → Prop) (s : β → β → Prop)
    [IsWellOrder α r] [IsWellOrder β s] :
    type (Sum.Lex r s) = type r + type s :=
  type_sum_lex r s

open Ordinal in
example : (1 : Ordinal) + ω = ω := one_add_omega0

open Ordinal in
example : (1 : Ordinal) + ω ≠ ω + 1 := by
  rw [one_add_omega0]
  exact (Order.lt_add_one_iff.mpr le_rfl).ne

example (a b c : Ordinal) (h : a + b = a + c) : b = c :=
  add_left_cancel h
```

タイプ `α ⊕ β` は、`α` のコピーと `β` のコピーを保持します。命令 `Sum.Lex r s` は、最初のコピーで `r` を使用し、2 番目のコピーで `s` を使用し、最初のコピーの各要素を 2 番目のコピーの各要素の下に置きます。したがって、最初の例は @prop:oar-add-type です。 2 番目と 3 番目の例は $1 + \omega = \omega \ne \omega + 1$ です。 3 番目では、`rw` が $1 + \omega$ を $\omega$ に変え、ゴールは $\omega \ne \omega + 1$ になります。補題 `Order.lt_add_one_iff` は、$a \le b$ のときに $a < b + 1$ になることを示しています。 $\omega \le \omega$ の証明である `le_rfl` を使用すると、$\omega < \omega + 1$ が得られ、`.ne` は厳密な不等式を $\ne$ に変換します。最後の例は、@prop:oar-add-laws のパート 4 の左キャンセルです。 Mathlib は、この種のすべての順序構造について一度証明します。そのため、名前の前に `Ordinal.` がありません。

## 掛け算

```lean
open Ordinal in
example {α β : Type} (r : α → α → Prop) (s : β → β → Prop)
    [IsWellOrder α r] [IsWellOrder β s] :
    type (Prod.Lex s r) = type r * type s :=
  type_prod_lex r s

open Ordinal in
example : (2 : Ordinal) * ω = ω :=
  mul_omega0 (by norm_num) (ofNat_lt_omega0 2)

open Ordinal in
example : ω * 2 = ω + ω := Ordinal.mul_two ω

example (a b c : Ordinal) : a * (b + c) = a * b + a * c := mul_add a b c
```

`β × α` のペアの順序 `Prod.Lex s r` は、最初の座標を `s` と比較し、次に 2 番目の座標を `r` と比較します。タイプは $\operatorname{type}(r) \cdot \operatorname{type}(s)$ で、係数は座標の逆順になります。これは @prop:oar-mul-type で、$A \otimes B$ も最初に $B$ の座標を比較します。補題 `mul_omega0` は、$0 < a < \omega$ の $a \cdot \omega = \omega$ と、$a = 2$ の 2 つの仮説が `norm_num` と `ofNat_lt_omega0` から得られることを示しています。 3 番目の例は $\omega \cdot 2 = \omega + \omega$ ですが、$\omega$ ではありません。最後は@prop:oar-mul-lawsの左分配法則その3です。 Mathlib には順序数に対する正しい分配法則はありません。それは誤りです。

## べき乗

```lean
open Ordinal in
example (a : Ordinal) : a ^ (0 : Ordinal) = 1 := opow_zero a

open Ordinal in
example (a b : Ordinal) : a ^ (b + 1) = a ^ b * a := opow_add_one a b

open Ordinal in
example {a b : Ordinal} (ha : a ≠ 0) (hb : Order.IsSuccLimit b) :
    a ^ b = ⨆ x : Set.Iio b, a ^ x.1 :=
  opow_limit ha hb

open Ordinal in
example : (2 : Ordinal) ^ ω = ω := ofNat_opow_omega0 2

open Ordinal in
example (a b c : Ordinal) : a ^ (b + c) = a ^ b * a ^ c := opow_add a b c

open Ordinal in
example (a b c : Ordinal) : a ^ (b * c) = (a ^ b) ^ c := opow_mul a b c
```

最初の 3 つの例は、@def:oar-exponentiation の 3 つのケースです。後継ケースは`opow_add_one`です。 Mathlib では、これを `b + 1` の代わりに `Order.succ b` とした `Ordinal.opow_succ` とも記述していますが、現在はその名前を非推奨としてマークしています。極限の場合、`Set.Iio b` は `b` より下の順序数のセットであり、`⨆ x : Set.Iio b, a ^ x.1` は $x$ に対する $a^x$ の上限です。 $a \ne 0$ という仮説が存在するのは、$0^\lambda = 0$ が、$0^0 = 1$ を含む値 $0^x$ の上限ではないためです。 4 番目の例は $2^\omega = \omega$ で、最後の 2 つは @prop:oar-exp-laws のパート 2 と 3 です。

## 割り算と正規形

```lean
open Ordinal in
example (a b : Ordinal) : b * (a / b) + a % b = a := div_add_mod a b

open Ordinal in
example (a b : Ordinal) (hb : b ≠ 0) : a % b < b := mod_lt a hb

open Ordinal in
example (b o : Ordinal) :
    (CNF b o).foldr (fun p r ↦ b ^ p.1 * p.2 + r) 0 = o :=
  CNF.foldr b o

open Ordinal in
example : CNF ω (ω ^ (2 : Ordinal) * 2 + 3) = [(2, 2), (0, 3)] := by
  have h3 : (3 : Ordinal) < ω := ofNat_lt_omega0 3
  rw [CNF.opow_mul_add one_lt_omega0 (by norm_num) (ofNat_lt_omega0 2)
      (h3.trans_le (left_le_opow ω (by norm_num)))]
  rw [CNF.of_lt (by norm_num) h3]
```

最初の 2 つの例は @thm:oar-division です。`a / b` は商 $q$ で、`a % b` は $a = b \cdot q + r$ の余り $r$ です。関数 `CNF b o` は、$o$ の基本 $b$ 正規形を、$(\beta_i, c_i)$、@def:oar-normal-form の指数および係数のペアのリストとして返します。 3 番目の例は、リストが $o$ を返すことを示しています。`foldr` はリストを右から実行し、これまでの合計の前に $b^{\beta_i} \cdot c_i$ を追加します。これが@thm:oar-cantor-normal-formの存在部分です。

最後の例では、$\omega^2 \cdot 2 + 3$ の正規形を計算します。補題 `CNF.opow_mul_add` は、$0 < c < b$ および $r < b^e$ の $b^e \cdot c + r$ の形式が、$r$ の形式の前にある $(e, c)$ のペアであることを示しています。その 4 つの仮説は、$1 < \omega$、$2 \ne 0$、$2 < \omega$、$3 < \omega^2$ です。補題 `CNF.of_lt` は、数値 $3 < \omega$ の形式 $[(0, 3)]$ を与えます。指数は `(2 : Ordinal)` と書かれます。単純な `2` は自然数となり、補題は一致しません。

## Mathlib にないもの

Mathlib には、Veblen 関数のファイルに `Ordinal.epsilon` としてイプシロン番号があり、$\varepsilon_0$ には `ε₀` が含まれます。また、カントール標準形式の $\varepsilon_0$ の下の順序数の表記法として `NONote` 型があり、@sec:oar-computing の比較、和、積が付いています。 @thm:oar-goodstein には遺伝的な塩基 $b$ 表記もグッドスタイン配列もありません。そのため、@thm:oar-goodstein は Mathlib にはありません。
