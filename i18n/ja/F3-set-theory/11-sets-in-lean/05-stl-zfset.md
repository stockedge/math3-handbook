---
title: 「ZFSet、リーンにおける ZFC のモデル」
---

Lean のタイプは ZFC のセットではありません。しかし、Lean は ZFC のセットをオブジェクトとして構築でき、Mathlib もそれを行います。結果は型 `ZFSet` で、そのメンバーは ZFC の公理を満たします。第 1 章、第 2 章、第 10 章のLeanセクションで使用されていたタイプです。

## プリセット

ZFC のセットは、そのメンバーによって決定され、そのメンバーもまたセットになります。ツリーはそのようなセットを記述します。ルートはセットであり、ノードの子はそのメンバーです。 Mathlib はこれを定義として受け入れます。

::: definition def:stl-pre-set (プリセット)
ユニバース `u` の **プリセット** は `PSet.mk α A` です。ここで、`α` は `Type u` のタイプであり、`A : α → PSet` はインデックスごとにプリセットを与えます。プリセットの`A a`がメンバーです。 2 つのプリセット `PSet.mk α A` と `PSet.mk β B` は拡張的に等しく、各 `A a` が何らかの `B b` と拡張的に等しく、各 `B b` が何らかの `A a` に拡張的に等しい場合、$\approx$ と書かれます。
:::

::: lean def:stl-pre-set
:::

$\approx$ の定義はツリー上の再帰であり、ツリーには下向きの無限分岐がないため、これは十分に根拠があります。 @fig:stl-pset-tree は、ツリーとしては異なりますが、拡張的には等しい 2 つのプリセットを示しています。

::: figure fig:stl-pset-tree {fig=f3-stl-pset-tree width=0.7}
子がタイプによってインデックス付けされるツリーとしてプリセットされます。左側では、インデックス タイプは `Bool` で、両方の子は空のプリセットです。右側では、インデックス タイプは `Unit` で、子が 1 つあります。 2 つは拡張的に等しいため、同じ `ZFSet`、$\{\emptyset\}$ になります。
:::

```lean
example : PSet.{0} := PSet.mk PEmpty (fun e => e.elim)
example (α : Type) (A : α → PSet.{0}) : PSet.{0} := PSet.mk α A
example (x : PSet) : PSet.mk x.Type x.Func = x := PSet.eta x
example : PSet.{0} := PSet.omega
```

最初の例は空のプリセットです。そのインデックス タイプ `PEmpty` にはメンバーがないため、子もありません。 3 番目は、各プリセットがインデックス タイプ `x.Type` の `PSet.mk` とそのファミリー `x.Func` であることを示しています。 `PSet.omega` は、自然数でインデックス付けされた $\omega$ のプリセットです。

## 商

@fig:stl-pset-tree のように、同じメンバーを持つ 2 つのプリセットが異なる可能性があるため、プリセットはまだ ZFC のセットではありません。タイプ `ZFSet` は、$\approx$ によるプリセットの商です。

```lean
example (α β : Type) (A : α → PSet.{0}) (B : β → PSet.{0}) :
    PSet.Equiv (PSet.mk α A) (PSet.mk β B) ↔
      (∀ a, ∃ b, PSet.Equiv (A a) (B b)) ∧ (∀ b, ∃ a, PSet.Equiv (A a) (B b)) := Iff.rfl
example : Type 1 := ZFSet.{0}
example (x y : PSet) : ZFSet.mk x = ZFSet.mk y ↔ PSet.Equiv x y := ZFSet.eq

example : ZFSet.mk (PSet.mk Bool (fun _ => ∅)) = ZFSet.mk (PSet.mk Unit (fun _ => ∅)) :=
  ZFSet.sound ⟨fun _ => ⟨(), PSet.Equiv.rfl⟩, fun _ => ⟨true, PSet.Equiv.rfl⟩⟩
```

`PSet.Equiv` は関係 $\approx$ であり、最初の例はその定義です。 `ZFSet.mk` は、プリセットをそのクラスに送信します。最後の例は、Leanの @fig:stl-pset-tree です。この証明により、一方の側の各子に対して、もう一方の側にも同じ値を持つ子が与えられます。

## 定理としての公理

::: theorem thm:stl-zfset-axioms (ZFSet は ZFC のモデルです)
プリセットが与えるメンバーシップにより、タイプ `ZFSet.{u}` は ZFC (@def:zfc-zfc) の各公理を満たします。 Mathlib は、各公理を `ZFSet` に関する定理として証明します。
:::

::: proof
構造について説明します。以下のリストに定理の名前を示します。 `ZFSet` は外延的等価による商であるため、外延性が成立します。空のセットは空のプリセットです。 $x$ と $y$ のペアは 2 つのメンバーを持つ型によってインデックス付けされ、`PSet.mk α A` の共用体は `A` のインデックスとそのメンバーのインデックスのペアによってインデックス付けされます。 `PSet.mk α A` の冪集合は `Set α` によってインデックス付けされます。インデックスの各サブセットはプリセットを与えます。分離すると、メンバーがプロパティを持つインデックスが保持されます。 `ZFSet.omega` には無限大が当てはまります。置換の場合、関数 $f$ の下にあるセットのイメージは、セットのインデックスによってインデックス付けされます。 Mathlib は、関数 $f$ ごとに、プリセットに転送できることを示しており、各関数を選択できます。基礎は木の誘導から続きます。選択肢は `Classical.choice` から続きます。
:::

::: lean thm:stl-zfset-axioms
:::

```lean
example (x y : ZFSet) (h : ∀ z : ZFSet, z ∈ x ↔ z ∈ y) : x = y := ZFSet.ext h
example (x : ZFSet) : x ∉ (∅ : ZFSet) := ZFSet.notMem_empty x
example (a b z : ZFSet) : z ∈ ({a, b} : ZFSet) ↔ z = a ∨ z = b := ZFSet.mem_pair
example (A y : ZFSet) : y ∈ A.sUnion ↔ ∃ z ∈ A, y ∈ z := ZFSet.mem_sUnion
example (A y : ZFSet) : y ∈ A.powerset ↔ y ⊆ A := ZFSet.mem_powerset
example (A y : ZFSet) (p : ZFSet → Prop) : y ∈ ZFSet.sep p A ↔ y ∈ A ∧ p y := ZFSet.mem_sep
```

これらは、第 1 章の順に、拡張性、空集合、ペアリング、和集合、べき乗集合、分離です。また、セクション 1.8 のリストです。

```lean
example : ∅ ∈ ZFSet.omega := ZFSet.omega_zero
example (n : ZFSet) (h : n ∈ ZFSet.omega) : insert n n ∈ ZFSet.omega := ZFSet.omega_succ h
example (f : ZFSet → ZFSet) [ZFSet.Definable₁ f] (x y : ZFSet) :
    y ∈ ZFSet.image f x ↔ ∃ z ∈ x, f z = y := ZFSet.mem_image
example (x : ZFSet) (h : x ≠ ∅) : ∃ y ∈ x, x ∩ y = ∅ := ZFSet.regularity x h
example (x : ZFSet) (h : ∅ ∉ x) : ZFSet.IsFunc x x.sUnion (ZFSet.choice x) :=
  ZFSet.choice_isFunc x h
```

最初の 2 つの例は、`ZFSet.omega` が帰納的 (@def:zfc-inductive)、つまり無限であることを示しています。 3 つ目は交換です。インスタンス `Definable₁ f` は、`f` がプリセットの関数から来ていることを示しています。 4 番目は基礎、5 番目は選択です。$x$ のメンバーが空でない場合、`ZFSet.choice x` は各メンバーのメンバーを選択する $x$ から $\bigcup x$ までの関数です。

## クラスと順序数

```lean
example : ZFClass.{0} = Set ZFSet.{0} := rfl
open ZFClass in
example : (Set.univ : ZFClass.{0}) ᶜ∉ Set.univ := ZFClass.univ_notCMem_univ
example (o : Ordinal) : o.toZFSet.IsOrdinal := ZFSet.isOrdinal_toZFSet o
example (a b : Ordinal) : a.toZFSet ∈ b.toZFSet ↔ a < b := Ordinal.toZFSet_mem_toZFSet_iff
```

ZFC のクラスは、式 (@def:zfc-class) で与えられるセットのコレクションです。 Mathlib はそれらをすべて受け入れます。`ZFClass` は `Set ZFSet` です。クラスは、`A` が `B` 内のセットのメンバーのクラスである場合、`A ᶜ∈ B` と書かれたクラスのメンバーです。 2 番目の例は、すべてのセットのクラスがそれ自体のメンバーではないことを示しています。マップ `Ordinal.toZFSet` は、セクション 11.3 の各順序数を `ZFSet` のフォン ノイマン集合に送信します。最後の 2 つの例は、結果が第 3 章の意味での順順序数であり、順順序数の順序をメンバーシップに変換することを示しています。したがって、順序数の 2 つの定義は一致します。

::: check chk:stl-zfset
1. `ZFSet` $\{\emptyset, \{\emptyset\}\}$ を与える 2 つのプリセットをツリーとして描画します。
2. `ZFSet` がプリセット自体のタイプではなく商であるのはなぜですか?
3. `ZFSet.regularity` は ZFC のどの公理を与えますか?
:::
