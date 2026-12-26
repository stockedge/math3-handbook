---
title: 誘導型
---

これまでの型は、Lean: `ℕ`、`Bool`、関数型に付属していました。このセクションでは新しいタイプを作成します。定義の 1 つの形式である帰納型は、自然数、リスト、ツリー、および @sec:typ-propositions の接続詞を与えます。

## コンストラクター

F1、@sec:numbers-in-lean は、`zero` 用と `succ` 用の 2 行で自然数のコピーを作成しました。各行は、新しいタイプの用語を構築する方法を指定します。同じ形式は、ウェイの有限リストに対しても機能します。

```lean
namespace F4

inductive Day where
  | mon | tue | wed | thu | fri | sat | sun
  deriving Repr

def Day.next : Day → Day
  | mon => tue | tue => wed | wed => thu | thu => fri
  | fri => sat | sat => sun | sun => mon

#eval Day.next Day.sun

end F4
```

```text
F4.Day.mon
```

::: definition def:typ-inductive-type (Inductive type) {lean="none: a form of definition of the type theory, not one declaration"}
**帰納型** $T$ は、**コンストラクター**の有限リストによって与えられます。各コンストラクターは関数であり、その型は $T$ で終わり、その引数は $T$ 自体の項である場合があります。 $T$ の項は、コンストラクターの有限個のアプリケーションによって構築された項です。異なるコンストラクターによって構築される項は異なり、各コンストラクターは単射的です。
:::

`Day` 型には、引数のない 7 つのコンストラクターがあります。 Leanのタイプ`Bool`は、`false`と`true`の2つで同じです。自然数には、定義されている型の引数を持つコンストラクターがあります。`Nat.succ` は自然数を受け取り、1 を与えます。コマンド `#print` は定義を示します。

```lean
#print Nat
```

```text
inductive Nat : Type
number of parameters: 0
constructors:
Nat.zero : ℕ
Nat.succ : ℕ → ℕ
```

数字 `3` は `Nat.succ (Nat.succ (Nat.succ Nat.zero))` を表しますが、Leanのカーネルは速度を上げるために数字をバイナリで保存します。 @fig:typ-nat-tree は、用語をコンストラクターのチェーンとして描画します。

::: figure fig:typ-nat-tree {fig=f4-typ-nat-tree width=1.0}
コンストラクターのツリーとしての `3 : ℕ` という用語: `succ` が 3 回適用され、最後に `zero` が配置されます。帰納型の項は、ノードがコンストラクターである有限ツリーです。
:::

@def:typ-inductive-type の最後の文はペアノの公理の内容 `succ n ≠ zero` であり、`succ m = succ n` は `m = n` を与えます。 Lean は、公理を使用せずに、型の定義から両方を証明します。

```lean
example (n : ℕ) : n + 1 ≠ 0 := Nat.succ_ne_zero n
example (m n : ℕ) (h : m + 1 = n + 1) : m = n := Nat.succ.inj h
```

## パラメータ: リストとオプション

An inductive type can take a type as a parameter. The type of lists of terms of `α` has two constructors: the empty list, and a term put in front of a list.

```lean
namespace F4

inductive MyList (α : Type) where
  | nil : MyList α
  | cons (a : α) (l : MyList α) : MyList α

#check MyList.cons 1 (MyList.cons 2 MyList.nil)

end F4
```

```text
MyList.cons 1 (MyList.cons 2 MyList.nil) : MyList ℕ
```

Lean の `List` には、同じ 2 つのコンストラクター `List.nil` と `List.cons` があり、`[]` と `a :: l` と書かれます。したがって、`[1, 2, 3]` は `1 :: 2 :: 3 :: []`、つまり @fig:typ-list-tree のツリーです。

::: figure fig:typ-list-tree {fig=f4-typ-list-tree width=1.0}
コンストラクターのツリーとしてのリスト `[1, 2, 3]`。 Each `cons` node has two children: the head, a term of `ℕ`, and the tail, a term of `List ℕ`.最後尾は`nil`です。
:::

タイプ `Option α` には、コンストラクター `none` および `some a` があります。 It is the type of a value that may be missing, as the predecessor of a natural number, which `0` does not have.

```lean
def F4.pred? : ℕ → Option ℕ
  | 0 => none
  | n + 1 => some n

#eval (F4.pred? 0, F4.pred? 5)
```

```text
(none, some 4)
```

## パターンマッチング

A function out of an inductive type is defined by one case for each constructor, as `Day.next` and `F4.pred?` are. Lean は、ケースがすべてのコンストラクターをカバーしていることを確認し、欠落しているコンストラクターをエラーとして報告します。 A binary tree with a number at each node shows the form with two recursive arguments.

```lean
namespace F4

inductive BTree where
  | leaf : BTree
  | node (l : BTree) (a : ℕ) (r : BTree) : BTree

def BTree.sum : BTree → ℕ
  | leaf => 0
  | node l a r => l.sum + a + r.sum

def BTree.mirror : BTree → BTree
  | leaf => leaf
  | node l a r => node r.mirror a l.mirror

#eval (BTree.node (.node .leaf 1 .leaf) 2 .leaf).sum

end F4
```

```text
3
```

The functions `sum` and `mirror` call themselves, on the subtrees `l` and `r`. Such a definition is a recursion, and @sec:typ-recursion says why Lean accepts it.

## 帰納型としてのロジック

The connectives of @sec:typ-propositions are inductive types too, in `Prop`. The type `Or a b` has two constructors, and `False` has none.

```lean
#print Or
#print False
```

```text
inductive Or : Prop → Prop → Prop
number of parameters: 2
constructors:
Or.inl : ∀ {a b : Prop}, a → a ∨ b
Or.inr : ∀ {a b : Prop}, b → a ∨ b
inductive False : Prop
number of parameters: 0
constructors:
```

これはルールを説明します。 A proof of `a ∨ b` was built by one of two constructors, so to use it you give one case for each (@fig:typ-or-cases). A proof of `False` would be built by a constructor, and there is none; so a function out of `False` needs no cases, and it has every type. The type `And a b` has one constructor with two arguments, and `Exists P` has one constructor that takes a witness `w` and a proof of `P w`. Equality is an inductive type with the one constructor `Eq.refl`, which `rfl` uses.

::: figure fig:typ-or-cases {fig=f4-typ-or-cases width=1.0}
A proof of `a ∨ b` is one of two boxes: `Or.inl ha` or `Or.inr hb`. To prove `c` from it, give a function from each box to `c`. The two arrows meet at `c`, and that is `Or.elim`.
:::

コンストラクターが 1 つある型は *構造体* です。 Its arguments are its fields, and Lean gives each field a name and a projection, as `h.1` and `h.2` for `And`. Chapter 4 builds the structures of algebra in this way.

An inductive type can also be a family of types, indexed by terms. The order `m ≤ n` on `ℕ` is the family `Nat.le m n` with two constructors: `n ≤ n`, and from `n ≤ m` to `n ≤ m + 1`. @exr:typ-even はこのように偶数を定義します。

::: check chk:typ-inductive
1. How many terms does an inductive type with the constructors `a`, `b` and `c`, none with arguments, have?
2. Give the constructors of `Option Bool`, and list all its terms.
3. Why can a function out of `False` be defined with no cases?
:::
