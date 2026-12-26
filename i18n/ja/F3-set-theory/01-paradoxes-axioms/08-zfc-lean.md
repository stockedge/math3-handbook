---
title: リーンの公理
---

Mathlib には `ZFSet` 型があり、その要素は ZFC のセットとして動作します。このセクションでは、この章の公理を `ZFSet` に関する事実として示します。 F1、セクション 10.9 と同様に、Lean を実行しなくても読むことができ、テキストで各行が説明されています。すべてのリストは Lean 4 と Mathlib でチェックされました。

## ZFSet タイプ

Lean では、各オブジェクトにはタイプがあり、`Set α` という意味でのセットは、`α` という 1 つのタイプのオブジェクトのセットです。その要素とセットの型が異なるため、このようなセットにはそれ自体を含めることはできません。これがラッセルのセクション 1.1 からの脱出方法です。 Zermelo の集合を研究するために、Mathlib は 1 つの型 `ZFSet` を構築します。そのオブジェクトは同じ型のオブジェクトの集合であり、それらの間にメンバーシップ関係 `x ∈ y` があります。第 11 章では、`ZFSet` がツリーからどのように構築されるかを示します。ここでは、Mathlib が定理として証明するその公理のみを使用します。

```lean
example (x y : ZFSet) (h : ∀ z : ZFSet, z ∈ x ↔ z ∈ y) : x = y :=
  ZFSet.ext h

example (x : ZFSet) : x ∉ (∅ : ZFSet) :=
  ZFSet.notMem_empty x
```

最初のリストは拡張性の公理です。`x` と `y` が同じ要素を持つという仮説 `h` から、定理 `ZFSet.ext` は `x = y` を与えます。 2 つ目は、`ZFSet` の空集合 `∅` には要素がないことを示しています。 `example` という単語は名前なしで事実を述べ、それを証明します。`:=` の後の用語は証明です。

## 集合を構成する公理

```lean
example (a b z : ZFSet) : z ∈ ({a, b} : ZFSet) ↔ z = a ∨ z = b :=
  ZFSet.mem_pair

example (A y : ZFSet) : y ∈ A.sUnion ↔ ∃ z ∈ A, y ∈ z :=
  ZFSet.mem_sUnion

example (A y : ZFSet) : y ∈ A.powerset ↔ y ⊆ A :=
  ZFSet.mem_powerset

example (A y : ZFSet) (p : ZFSet → Prop) : y ∈ ZFSet.sep p A ↔ y ∈ A ∧ p y :=
  ZFSet.mem_sep
```

各行は「条件が成立する場合に限り、$y$ は新しいセットに含まれる」という形式を持ち、これはセクション 1.3 と 1.4 の公理の強い形式です。 `{a, b}` のペアには、要素 `a` と `b` があります。本文中では $\bigcup A$ と書かれているユニオン `A.sUnion` は、`A` の要素の要素を持っています。冪集合 `A.powerset` には、`A` のサブセットがあります。 `ZFSet.sep p A`のセットは$\{y \in A : p(y)\}$となります。ここで、`p` は、セクション 1.2 の式だけでなく、タイプ `ZFSet → Prop` のセットの任意のプロパティです。Leanはプロパティを定量化できるため、1 つの定理 `ZFSet.mem_sep` が分離スキーマ全体の代わりになります。

交換品も同様の形状となります。集合から集合への関数 `f` の場合、`ZFSet.image f A` は集合 $f[A]$ であり、`ZFSet.mem_image` は、一部の `z ∈ A` が `f z = y` である場合に限り、`y ∈ ZFSet.image f A` であると言います。 Mathlib は、クラス インスタンス `ZFSet.Definable₁ f` の意味で、`f` が定義可能であることを要求します。この本の機能のために、Leanは `ZFSet.image (fun x => ({x} : ZFSet)) A` のように、このインスタンス自体を見つけます。

## 無限と基礎

```lean
example : (∅ : ZFSet) ∈ ZFSet.omega :=
  ZFSet.omega_zero

example (n : ZFSet) (h : n ∈ ZFSet.omega) : insert n n ∈ ZFSet.omega :=
  ZFSet.omega_succ h

example (x : ZFSet) (h : x ≠ ∅) : ∃ y ∈ x, x ∩ y = ∅ :=
  ZFSet.regularity x h

example (x : ZFSet) : x ∉ x :=
  ZFSet.mem_irrefl x
```

`ZFSet.omega`のセットは$\omega$となります。最初の 2 行は帰納的であることを示しています。これには `∅` が含まれ、各 `n` には `insert n n` (つまり $n \cup \{n\} = S(n)$) が含まれます。 3 行目は、@def:zfc-foundation の形式の基礎の公理です。空ではない各 `x` には、$x \cap y = \emptyset$ を持つ要素 `y` があります。最後の行は @thm:zfc-no-self-member のパート 1 です。

## ラッセルの主張

セクション 1.1 のラッセルのパラドックスの証明では、関係の論理のみが使用されます。したがって、任意の型 `α` 上の任意の関係 `mem` に対してそれを述べることができ、2 つのケースでそれを証明できます。

```lean
theorem no_russell_set {α : Type} (mem : α → α → Prop) :
    ¬ ∃ r, ∀ x, mem x r ↔ ¬ mem x x := by
  rintro ⟨r, hr⟩
  by_cases hrr : mem r r
  · exact (hr r).mp hrr hrr
  · exact hrr ((hr r).mpr hrr)

theorem no_universal_set (U : ZFSet) : ∃ x, x ∉ U := by
  let r := ZFSet.sep (fun x => x ∉ x) U
  refine ⟨r, fun hU => ?_⟩
  by_cases h : r ∈ r
  · exact (ZFSet.mem_sep.mp h).2 h
  · exact h (ZFSet.mem_sep.mpr ⟨hU, h⟩)
```

`no_russell_set` では、`rintro ⟨r, hr⟩` 行は `r` とファクト `hr` を受け取ります。これは、各 `x` について、`mem x x` でない場合にのみ `mem x r` になることを示します。 2つのケースは@fig:zfc-russellの2つのケースです。 `mem r r` の場合、`(hr r).mp` はそれを `¬ mem r r` に変換します。これを `hrr` に適用すると矛盾が生じます。そうでない場合、`(hr r).mpr` は `mem r r` を返します。

定理 `no_universal_set` は @thm:zfc-no-universal-set です。集合 `r` は $\{x \in U : x \notin x\}$ であり、`refine` の後の目標は、`hU : r ∈ U` から矛盾を導き出すことです。 `r ∈ r` の場合、`ZFSet.mem_sep` は `r ∉ r` と言います。 `r ∉ r` の場合、`r` は `U` 内にあり、$x \notin x$ を満たすため、`ZFSet.mem_sep` はそれを `r` に置きます。 Mathlib には `ZFClass` 型のクラスもあり、すべてのセットのクラスが `ZFClass.univ_notCMem_univ` のようにそれ自体のメンバーではないことが証明されています。

::: check chk:zfc-lean
1. このセクションのどの定理が分離スキーマですか? なぜLeanでは 1 つの定理で十分ですか?
2. `ZFSet.omega_succ` の 1.5 項の表記における `insert n n` は何を表しますか?
3. `no_universal_set` で、2 番目のケースは `r ∈ r` を示すためにどの仮説を使用しますか?
:::
