---
title: リーンにおけるペア、関数、オメガ
---

セクション 1.8 では、Mathlib の型 `ZFSet` に関する定理として公理を示しました。このセクションでは、この章の構成、つまりクラトフスキー対、積、関数のセット、およびフォン・ノイマン順序数としての自然数を示します。前と同様に、Lean を実行しなくてもセクションを読むことができます。すべてのリストは Lean 4 と Mathlib でチェックされました。

## ペアと製品

```lean
example (a b : ZFSet) : ZFSet.pair a b = {{a}, {a, b}} :=
  rfl

example (a b c d : ZFSet) : ZFSet.pair a b = ZFSet.pair c d ↔ a = c ∧ b = d :=
  ZFSet.pair_inj

example (A B z : ZFSet) : z ∈ ZFSet.prod A B ↔ ∃ a ∈ A, ∃ b ∈ B, z = ZFSet.pair a b :=
  ZFSet.mem_prod

example (A B : ZFSet) :
    ZFSet.prod A B = ZFSet.pairSep (fun _ _ => True) A B :=
  rfl
```

最初の行は、Mathlib のペアが @def:zrel-kuratowski-pair の Kuratowski ペアであることを示しています。証明 `rfl` は、定義により 2 つの辺が等しいことを意味し、証明するものは何もありません。 2 行目は @thm:zrel-pair で、3 行目は、@def:zrel-product のように、`ZFSet.prod A B` の要素が `A` の最初の座標と `B` の 2 番目の座標のペアであることを示しています。

最後の行は、Mathlib が製品を構築する方法を示しています。集合 `ZFSet.pairSep p A B` は $\{(a, b) : a \in A, b \in B, p(a, b)\}$ であり、Mathlib では `ZFSet.powerset (ZFSet.powerset (A ∪ B))` である $\mathcal{P}(\mathcal{P}(A \cup B))$ と分けて定義しています。これが@prop:zrel-product-setの証です。本品は`p`の性質が常に成立するケースとなります。

## 機能

```lean
example (A B f : ZFSet) :
    f ∈ ZFSet.funs A B ↔ f ⊆ ZFSet.prod A B ∧ ∀ z ∈ A, ∃! w, ZFSet.pair z w ∈ f :=
  ZFSet.mem_funs

example (A B : ZFSet) : ZFSet.funs A B = ZFSet.sep (ZFSet.IsFunc A B) (ZFSet.powerset (ZFSet.prod A B)) :=
  rfl

example (B : ZFSet) : (∅ : ZFSet) ∈ ZFSet.funs ∅ B := by
  rw [ZFSet.mem_funs]
  constructor
  · intro z hz
    exact absurd hz (ZFSet.notMem_empty z)
  · intro z hz
    exact absurd hz (ZFSet.notMem_empty z)
```

`ZFSet.funs A B`のセットは$B^A$となります。最初のリストでは、その要素が $A \times B$ のサブセット `f` であり、各 `z ∈ A` が $(z, w) \in f$ を持つ `w` を 1 つだけ持つことを示しています。これは @def:zrel-function で、ドメインとコドメインの名前が付けられています。性質は`ZFSet.IsFunc A B f`で、2行目は@prop:zrel-functions-setの証明と同様に$\mathcal{P}(A \times B)$から分離して`ZFSet.funs A B`を切り出したことを示しています。

3 番目のリストは @ex:zrel-small-exponents のパート 2 です。空のセットは $\emptyset$ から $B$ までの関数です。証明は短い戦術の証明です。戦術 `rw` はメンバーシップをプロパティ `IsFunc` に置き換え、`constructor` はそれを 2 つの部分に分割します。各部分は $\emptyset$ の要素 `z` に関する記述であり、`ZFSet.notMem_empty z` は要素が存在しないと述べています。

## 自然数

Mathlib には、第 3 章で学習する順順序数の型 `Ordinal` と、各順順序数をノイマン集合に送信するマップ `Ordinal.toZFSet` があります。自然数に関しては、セクション 2.4 の集合が得られます。

```lean
example : Ordinal.toZFSet 0 = ∅ :=
  Ordinal.toZFSet_zero

example : Ordinal.toZFSet 1 = {∅} := by
  rw [show (1 : Ordinal) = 0 + 1 by simp, Ordinal.toZFSet_add_one, Ordinal.toZFSet_zero]
  rfl

example (o : Ordinal) : Ordinal.toZFSet (o + 1) = insert o.toZFSet o.toZFSet :=
  Ordinal.toZFSet_add_one o

example (a b : Ordinal) : a.toZFSet ∈ b.toZFSet ↔ a < b :=
  Ordinal.toZFSet_mem_toZFSet_iff

example : ZFSet.IsOrdinal (Ordinal.toZFSet 3) :=
  ZFSet.isOrdinal_toZFSet 3

example : (Ordinal.toZFSet 3).IsTransitive :=
  (ZFSet.isOrdinal_toZFSet 3).isTransitive
```

最初の 3 行はナチュラルの定義です: $0 = \emptyset$、$1 = \{\emptyset\}$、$o + 1$ のセットは `insert o o`、つまり $o \cup \{o\} = S(o)$ です。 $1$ の証明では、$1$ を $0 + 1$ に書き換え、その前の 2 行を使用します。 4 行目は、すべての順序数に対する @prop:zrel-order-membership のパート 1 です。$a$ のセットが $b$ のセットの要素である場合に限り、$a < b$ となります。

最後の 2 行は、集合 $3 = \{0, 1, 2\}$ が Mathlib の `ZFSet.IsOrdinal` の意味での順序数であるため、@prop:zrel-nat-transitive が言うように推移的であることを示しています。第 3 章では順序数を定義し、そのLeanセクションでは `ZFSet.IsOrdinal` を完全に示しています。セクション 1.8 の集合 `ZFSet.omega` は、これらの自然体の集合である $\omega$ です。

::: check chk:zrel-lean
1. $a \in A$ および $b \in B$ の場合に限り、$(a, b) \in A \times B$ というLean ステートメントを作成します。 Mathlib では `ZFSet.pair_mem_prod` として証明されます。
2. `ZFSet.funs` の定義では、累乗集合とは別に、第 1 章のどの公理が使用されますか?
3. `∅` と中括弧で書かれた `Ordinal.toZFSet 2` は何に相当しますか?
:::
