---
title: 順数の商としての序数
---

Mathlib は、基数を構築する方法、および第 3 章で順序タイプ (@def:wo-order-type) を定義した方法と同じ方法で順序数を構築します。順順序数は、同型の整次数に共通するものです。

## 整った注文のタイプ

タイプ `α` の適切な順序は、インスタンス `IsWellOrder α r` との関係 `r` です。その順序数は `Ordinal.type r` です。

::: proposition prop:stl-ordinal-quotient (商としての序数)
`α` の `r` と `β` の `s` (`Type u` の `α` と `β`) の 2 つの整数 `r` は、順序同型 `r ≃r s` がある場合に限り、同じ順序数を持ちます。型 `Ordinal.{u}` は、次数同型による `Type u` の整数の商であり、`Type (u + 1)` に存在します。
:::

::: proof
型の同型と同様に、整次の同型は帰納的、対称的、推移的です。 Mathlib では、この関係により `Ordinal.{u}` を商として定義し、`type r` を `r` のクラスとして定義します。 2 つのクラスは、それらの井戸順序が同型である場合、正確に等しくなります。商は `Type u` のすべてのタイプから構築されるため、`Type (u + 1)` に存在します。
:::

::: lean prop:stl-ordinal-quotient
:::

```lean
open Ordinal

example {α : Type} (r : α → α → Prop) [IsWellOrder α r] : Ordinal.{0} := type r
example {α β : Type} (r : α → α → Prop) (s : β → β → Prop)
    [IsWellOrder α r] [IsWellOrder β s] :
    type r = type s ↔ Nonempty (r ≃r s) := type_eq
example : type ((· < ·) : ℕ → ℕ → Prop) = ω := type_nat_lt
```

2 番目の例は @prop:stl-ordinal-quotient です。 3 番目は、$\mathbb{N}$ の通常の注文のタイプが $\omega$ であることを示しています。

## 初期セグメント

第 3 章では、各順順序数は小さい順順序数の集合であり、整次数の要素 $a$ は $a$ より下のセグメントの順序タイプを与えます。 Mathlib では、これを順序数 `typein r a` と呼びます。マップ `enum r` は逆に進みます。`type r` より下の順序数をその場所の要素に取ります。

```lean
example {α : Type} (r : α → α → Prop) [IsWellOrder α r] (a : α) :
    typein r a < type r := typein_lt_type r a
example {α : Type} (r : α → α → Prop) [IsWellOrder α r] (a b : α) :
    typein r a < typein r b ↔ r a b := typein_lt_typein r
example {α : Type} (r : α → α → Prop) [IsWellOrder α r] (o : Ordinal) (h : o < type r) :
    typein r (enum r ⟨o, h⟩) = o := typein_enum r h
```

最初の例は、適切な初期セグメントのタイプが @prop:wo-no-segment-iso のように小さいことを示しています。 2 つ目は、`typein r` が順序 `r` を順序数に埋め込んだものであることを示し、3 つ目は、`enum r` がその逆であることを示しています。

## ブラリとフォルティのパラドックス

ZFC では、順序数はセット (@thm:wo-burali-forti) を形成しません。 Lean では、`Type 0` の順序数は `Ordinal.{0}` という型を形成しますが、これは `Type 1` に存在します。このパラドックスは宇宙についてのステートメントになります。 `Type u` のある型と同等の場合、型は `Small.{u}` になります。

::: proposition prop:stl-not-small (リーンのブラリ・フォルティ)
タイプ `Ordinal.{u}` は、`Type u` のどのタイプとも等価ではありません。
:::

::: proof
`e : Ordinal.{u} ≃ α` で、`α` が `Type u` であるとします。順序数の順序を `e` に沿って `α` に移動します。これにより、`α` に適切な順序が与えられ、`Ordinal.{u}` のすべての順序数の型である `Ordinal.{u}` の順序数 $o$ が得られます。 $o$ の下の順序数は、この順序の適切な初期セグメントを形成し、その型は、@thm:wo-burali-forti の証明のように、$o$ 自体です。したがって、順序はそれ自体の適切な初期セグメントと同型ですが、@prop:wo-no-segment-iso ではこれが禁止されています。
:::

::: lean prop:stl-not-small
:::

```lean
example : Type 1 := Ordinal.{0}
example : ¬ Small.{0} Ordinal.{0} := not_small_ordinal
example : Ordinal.univ.{0, 1} = type ((· < ·) : Ordinal.{0} → Ordinal.{0} → Prop) :=
  type_lt_ordinal.symm
example (c : Cardinal.{0}) : Cardinal.lift.{1} c < Cardinal.univ.{0, 1} := Cardinal.lift_lt_univ c
```

2 番目の例は、$u = 0$ の @prop:stl-not-small です。最後の 2 つの例では、`Type 1` から `Ordinal.{0}` までのすべての順序を調べます。その型は `Ordinal.{1}` の順序数であり、`Ordinal.univ.{0, 1}` と呼ばれます。同様に、`Cardinal.{1}` の基数 `Cardinal.univ.{0, 1}` は `Cardinal.{0}` の基数であり、`Cardinal.{1}` に持ち上げられた `Cardinal.{0}` の各基数はその下にあります。第 3 章の証明では矛盾が見つかりました。Leanは代わりに、より大きな宇宙を見つけます。

::: check chk:stl-ordinal
1. `type ((· < ·) : Fin 5 → Fin 5 → Prop)`とは何ですか？
2. `Small.{0} α` はタイプ `α` について何と言っていますか?
3. `Ordinal.univ.{0, 1}` はどの宇宙に住んでいて、`Ordinal.{0}` はどの宇宙に住んでいますか?
:::
