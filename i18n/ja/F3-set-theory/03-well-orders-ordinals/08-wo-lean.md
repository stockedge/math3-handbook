---
title: Lean の整次数と順序数
---

このセクションでは、Lean と Mathlib がこの章の主な結果をどのように述べているかを示します。 F1 と同様に、Lean を実行しなくても読むことができ、テキストで各行の説明が表示されます。すべてのリストは Lean 4 と Mathlib でチェックされました。

Mathlib は、この章で集合を扱う型、および $W$ に $<$ を記述した型 `α` のリレーション `r : α → α → Prop` を扱います。 Mathlib の順序数はノイマン集合ではありません。@sec:wo-order-types のように、同型写像までの整数です。このセクションの最後には、ZFC の Mathlib モデル内にフォン ノイマンの順序数も表示されます。

## 順調な注文

クラス `IsWellOrder α r` は、`r` が `α` 上の厳密な線形順序であり、十分な根拠があることを示しています。空ではない各セットにその下に何もない要素がある場合、リレーションは十分に根拠があります。線形順序の場合、これは最小要素であるため、クラスは @def:wo-well-order の内容を示します。

```lean
example : IsWellOrder ℕ (· < ·) := inferInstance

example : ¬ WellFounded ((· < ·) : ℤ → ℤ → Prop) := by
  intro h
  obtain ⟨m, -, hm⟩ := h.has_min Set.univ ⟨0, trivial⟩
  exact hm (m - 1) trivial (by omega)
```

最初の行は、Leanに、`<` が $\mathbb{N}$ を適切に順序付けているという証拠を見つけるように依頼し、`inferInstance` がそれをライブラリで見つけます。これが F1 の秩序ある原則です。 2 番目のリストは、サブセットのない形式の @ex:wo-not-well のパート 1 です。つまり、$\mathbb{Z}$ 全体には最小要素がありません。 `h` が、`<` は `ℤ` に十分な根拠があると言ったとします。すべての整数のセットに適用される補題 `h.has_min` は、0 を含むため空ではありませんが、整数 `m` と、セットの要素が `m` より下にないという証明 `hm` を与えます。しかし、`m - 1` はセット内で `m` の下にあり、戦術 `omega` は `m - 1 < m` を証明します。したがって、`hm` は矛盾を生じます。

## 正常な順序の比較

Mathlib は、初期セグメント埋め込みを `InitialSeg r s` または `r ≼i s` として書き込みます。これは、`α` を `β` に注入していくもので、そのイメージは `β` の最初のセグメントであり、`β` のすべてである可能性があります。したがって、`Nonempty (InitialSeg r s)` は、@sec:wo-comparison のリレーション $A \preceq B$ です。 Mathlib は順序数の順序を通じて @thm:wo-comparison を証明し、以下のリストはそこから定理を復元します。

```lean
open Ordinal in
example {α β : Type} (r : α → α → Prop) (s : β → β → Prop)
    [IsWellOrder α r] [IsWellOrder β s] :
    Nonempty (InitialSeg r s) ∨ Nonempty (InitialSeg s r) := by
  rcases le_total (type r) (type s) with h | h
  · exact Or.inl (type_le_iff.mp h)
  · exact Or.inr (type_le_iff.mp h)

example {α β : Type} (r : α → α → Prop) (s : β → β → Prop)
    [IsWellOrder α r] [IsWellOrder β s] (f g : InitialSeg r s) : f = g :=
  Subsingleton.elim f g
```

ここで、`type r` は、整った順序の `r` の順序数であり、@def:wo-order-type の意味での順序タイプです。 Mathlib では順序数は線形に並べられ、`le_total` は $\operatorname{type}(r) \le \operatorname{type}(s)$ またはその逆になります。補題 `type_le_iff` は、`r` を `s` に埋め込む初期セグメントがある場合に、$\operatorname{type}(r) \le \operatorname{type}(s)$ が正確に成立することを示しています。コマンド `rcases` は 2 つのケースを分割し、`Or.inl` と `Or.inr` はどちら側を選択します。

2 番目の例は、定理の一意性の部分で、@prop:wo-iso-unique が含まれています。 Mathlib は、`r` から `s` への初期セグメント埋め込みのタイプには最大 1 つの要素しかないことを証明しています。このような型の名前は `Subsingleton` で、`Subsingleton.elim` はその要素のいずれか 2 つが等しいことを示します。

## 注文タイプ、セグメント、制限

```lean
open Ordinal in
example : type ((· < ·) : ℕ → ℕ → Prop) = ω := type_nat_lt

open Ordinal in
example {α : Type} (r : α → α → Prop) [IsWellOrder α r] (a : α) :
    typein r a < type r :=
  typein_lt_type r a

open Ordinal in
example (o : Ordinal) : o = 0 ∨ o ∈ Set.range Order.succ ∨ Order.IsSuccLimit o :=
  zero_or_succ_or_isSuccLimit o

open Ordinal in
example : Order.IsSuccLimit ω := isSuccLimit_omega0
```

最初の行は、@ex:wo-order-types と同様に、$\mathbb{N}$ のタイプが $\omega$ であることを示しています。関数 `typein r a` は、@eq:wo-typein の順序数 $\operatorname{type}(W_a)$ である `a` の下のセグメントの注文タイプであり、2 番目の例では、注文全体のタイプより下であることを示しています。その逆は `Ordinal.enum r` で、`type r` より下の順序数をその場所の `α` の要素に取ります。

3 番目の例は @prop:wo-three-kinds です。順序数は `0` であるか、後継関数 `Order.succ` の範囲内であるか、または制限値です。 Mathlib の極限の名前は `Order.IsSuccLimit` で、任意の次数、つまり極小ではなく、その直下に要素を持たない要素に対して定義されます。 4 番目の例は、$\omega$ が制限、@ex:wo-limits のパート 1 であることを示しています。

## フォン・ノイマン順序数とブラリ・フォルティ

Mathlib には Lean 内に ZFC のモデル (タイプ `ZFSet`) があり、その中の `ZFSet.IsOrdinal x` は、`x` が @def:wo-ordinal と同様にフォン ノイマン順序数であることを示しています。マップ `Ordinal.toZFSet` は、Mathlib の各順序数をそのフォン ノイマン集合に送信します。

```lean
example (x y : ZFSet) (hx : x.IsOrdinal) (hy : y ∈ x) : y.IsOrdinal :=
  hx.mem hy

example (x : ZFSet) (hx : x.IsOrdinal) : x.IsTransitive :=
  hx.isTransitive

example (a b : Ordinal) : a.toZFSet ∈ b.toZFSet ↔ a < b :=
  Ordinal.toZFSet_mem_toZFSet_iff

example : ¬ Small.{0} Ordinal.{0} := not_small_ordinal
```

最初の例は、@prop:wo-ordinal-elements のパート 1 です。順序数の要素は順序数です。 2 つ目は、順序数が推移的な集合であることを示しています。 3 番目は、Mathlib の順序数の順序がフォン ノイマン集合間のメンバーシップであること、つまり @prop:wo-ordinal-trichotomy のステートメント $\alpha < \beta \iff \alpha \in \beta$ であることを示しています。

最後の行は、Burali-Forti のパラドックス、@thm:wo-burali-forti です。Leanには適切なクラスがありません。代わりにユニバースの階層があります。ユニバース 0 の型は集合の役割を果たし、そのような型の整数順順序数である `Ordinal.{0}` はユニバース 1 の型です。`Small.{0} Ordinal.{0}` は、これらの順序数がユニバース 0 の何らかの型と全単射であるとします。補題 `not_small_ordinal` は、それらがそうではないことを示します。つまり、集合の順序数は集合を形成しません。
