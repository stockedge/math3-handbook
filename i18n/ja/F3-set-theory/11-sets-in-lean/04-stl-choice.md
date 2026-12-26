---
title: 無駄のない選択
---

ZFC では、選択は他の公理の中の 1 つです (@def:zfc-choice)。 Lean では、これは Mathlib が型理論に追加する 3 つの公理のうちの 1 つであり、Mathlib のほとんどがこれを使用します。

## 公理

公理 `Classical.choice` は、型が空ではないことの証明を取得し、その型のメンバーを返します。

```lean
noncomputable example (α : Sort _) (h : Nonempty α) : α := Classical.choice h
example (p : Prop) : p ∨ ¬ p := Classical.em p

noncomputable def pick (s : Set ℕ) (h : s.Nonempty) : ℕ := h.some
example (s : Set ℕ) (h : s.Nonempty) : pick s h ∈ s := h.some_mem
```

`Nonempty α` の証明には、`α` にメンバーがいることが示されていますが、メンバーの名前は記載されていません。いずれにせよ、公理は 1 つに名前を付けます。そして、これが選択される内容です。 2番目の例は排中律です。Leanのコア ライブラリは、ディアコネスクの議論により、Leanの古典的論理は選択から来ることを証明しています。

選択を使用する定義は計算できないため、最初の例および `pick` と同様に、Lean はそれに `noncomputable` をマークするように求めます。関数 `pick` は、自然数の空でないセットの一部のメンバーを返します。最後の例では、値がセット内にあることを示しています。 Lean は `pick` を評価できませんが、それに関する事実を証明することはできます。

## 3つの公理

コマンド `#print axioms` は、定理が使用する公理を、その証明で呼び出されるすべての補題を通じてリストします。

```lean
theorem two_ne_three : (2 : ℕ) ≠ 3 := by decide
#print axioms two_ne_three

theorem em_example (p : Prop) : p ∨ ¬ p := Classical.em p
#print axioms em_example
```

`two_ne_three` の場合、Leanは、定理は公理に依存しないと答えます。`decide` が答えを計算します。 `em_example` の場合、`propext`、`Classical.choice`、および `Quot.sound` がリストされます。これらは Mathlib の 3 つの公理です。 1 つ目は、等価なステートメントは等しいと述べています。 3 番目は、関連するメンバーが商内で同じクラスを持つことを示しており、そこから Lean は値が等しい関数が等しいことを証明します。セクション 11.2、11.3、および 11.5 の商はこれに基づいています。

## ゾーンの補題

```lean
example {α : Type} (S : Set (Set α))
    (h : ∀ c ⊆ S, IsChain (· ⊆ ·) c → ∃ ub ∈ S, ∀ s ∈ c, s ⊆ ub) :
    ∃ m, Maximal (· ∈ S) m :=
  zorn_subset S h
#print axioms Function.Embedding.total
```

最初の例は、集合の族に対する Zorn の補題 (@thm:cho-zorn) です。第 7 章では、選択、Zorn の補題、および整序定理が ZF (@thm:cho-equivalence) に対して同等であることを証明しました。 Mathlib は選択を前提としているため、他の 2 つを証明しますが、同等であるかどうかは示しません。最後の行は、セクション 11.2 の型の比較可能性が 3 つの公理すべてを使用していることを示しています。

::: check chk:stl-choice
1. `pick` の定義に `noncomputable` とマークする必要があるのはなぜですか?
2. Mathlib のほとんどの定理について `#print axioms` が示す 3 つの公理に名前を付けます。
3. 自然数に関する記述の `decide` による証明には選択が使用されますか?
:::
