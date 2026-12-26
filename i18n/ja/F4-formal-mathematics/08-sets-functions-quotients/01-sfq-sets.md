---
title: 述語としてのセット
---

F1、第 4 章では、要素関係を基本概念として、セットをオブジェクトのコレクションとして扱いました。 Lean にはセットという別個の概念がありません。自然数の集合は自然数の特性です。要素は保持され、その他の要素は保持されません。このセクションでは、Mathlib がこのアイデアに基づいて集合を構築する方法と、F1 の恒等式がどのように短い証明になるかを示します。

## セットは型に対する述語です

この本の冒頭で、Mathlib は `Set` を 1 つのフィールドを持つ構造体として定義します。

```lean
#print Set
```

```text
structure Set.{u} (α : Type u) : Type u
number of parameters: 1
fields:
  Set.Mem : α → Prop
constructor:
  Set.ofPred.{u} {α : Type u} (Mem : α → Prop) : Set α
```

::: definition def:sfq-set-as-predicate (Set as a predicate) {lean="none: the structure Set of Mathlib, printed above"}
タイプ `α` の場合、`α` の **述語として設定** は項 `s : Set α` です。 1 つの述語 `s.Mem : α → Prop` を保持し、`x ∈ s` は `s.Mem x` を意味します。セットビルダー用語 `{x | p x}` は `Set.ofPred p` です。
:::

各セットは 1 つのタイプで存在します。偶数の集合は`Set ℕ`の項であり、その要素はすべて自然数である。 `1 : ℕ` と `{1} : Set ℕ` は型が異なるため、F1 のように、数値 1 と集合 $\{1\}$ の両方を保持する集合はありません。 F3 は、要素関係を唯一の基本概念として、別の方法で集合に基づいて数学を構築します。

この章の冒頭の @fig:sfq-opening は、1 つのセットを 3 つの方法 (型の領域として、述語として、および独自の型として) で描画します (セクション 8.5)。

Mathlib の古いバージョンと Lean の多くのテキストでは、`Set α` を関数型 `α → Prop` 自体として定義しています。その後、セットを要素に適用でき、`s x` は `x ∈ s` と同じになります。ピンでは、`s x` はエラーです。

```text
error: Function expected at
  s
but this term has type
  Set α

Note: Expected a function because this term is being applied to the argument
  x
```

`s x` の代わりに `x ∈ s` と書き込みます。考え方は両方のバージョンで同じです。セットは述語であり、セットを与えることはその要素のプロパティを与えることです。

## メンバーシップとセットビルダーの表記

`{x | p x}` のメンバーシップは定義上 `p x` であるため、`p x` の証明がメンバーシップの証明となります。

```lean
example : (4 : ℕ) ∈ {x : ℕ | Even x} := ⟨2, rfl⟩
example : (4 : ℕ) ∈ {x : ℕ | Even x} := by decide
example (p : ℕ → Prop) (x : ℕ) : (x ∈ {y | p y}) = p x := rfl
```

最初の証明では、`Even 4` の定義を `∃ r, 4 = r + r` として使用します。セットビルダーセットのメンバーシップをプロパティに変換する補題は、`Set.mem_ofPred_eq` です。古い名前 `Set.mem_setOf_eq` はまだピンで機能しますが、非推奨であるという警告が表示されます。

```text
warning: `Set.mem_setOf_eq` has been deprecated: Use `Set.mem_ofPred_eq` instead
```

これはセクション 6.6 の状況です。別のバージョンの Mathlib を使用するツールまたは書籍では、ピンとは異なる名前が付けられる可能性があります。ここで、警告は新しい補題に名前を付けます。

## 包含、結合、交差

F1 の操作は、そのメンバーのロジックによって定義されます。以下の各行は `Iff.rfl` によって証明されるため、それぞれの定義が成り立ちます。

```lean
example (α : Type) (s t : Set α) (x : α) : x ∈ s ∪ t ↔ x ∈ s ∨ x ∈ t := Iff.rfl
example (α : Type) (s t : Set α) (x : α) : x ∈ s ∩ t ↔ x ∈ s ∧ x ∈ t := Iff.rfl
example (α : Type) (s : Set α) (x : α) : x ∈ sᶜ ↔ x ∉ s := Iff.rfl
example (α : Type) (s t : Set α) : s ⊆ t ↔ ∀ x, x ∈ s → x ∈ t := Iff.rfl
```

補数の `sᶜ` は、タイプ `α` で取得されます。 F1 では、補数にはユニバース セットが必要です。ここでのタイプは宇宙です。全体の型は `Set.univ : Set α` で、空のセットは `∅` です。

`s ⊆ t` を証明するには、要素を取得し、それが `s` にあることを証明します。

```lean
example (α : Type) (s t : Set α) : s ∩ t ⊆ s ∪ t := by
  intro x hx
  exact Or.inl hx.1
```

証明 `hx : x ∈ s ∩ t` は接続詞の証明なので、`hx.1 : x ∈ s` です。次に、`Or.inl` は論理和 `x ∈ s ∨ x ∈ t` の左辺を与えます。

## F1の拡張性とアイデンティティ

同じ要素を持つ 2 つのセットは等しいです。Leanでは、これは補題 `Set.ext` です。

```lean
#check @Set.ext
```

```text
@Set.ext : ∀ {α : Type u_1} {a b : Set α}, (∀ (x : α), x ∈ a ↔ x ∈ b) → a = b
```

戦術 `ext x` はそれを適用し、`x` を導入します。そして、目標は 1 つの要素に関する等価性であり、第 3 章のロジックがそれを証明します。これは、最初に手作業で証明された F1 の分配法則 @prop:distributive-sets です。

```lean
example (α : Type) (s t u : Set α) : s ∩ (t ∪ u) = (s ∩ t) ∪ (s ∩ u) := by
  ext x
  constructor
  · rintro ⟨hs, ht | hu⟩
    · exact Or.inl ⟨hs, ht⟩
    · exact Or.inr ⟨hs, hu⟩
  · rintro (⟨hs, ht⟩ | ⟨hs, hu⟩)
    · exact ⟨hs, Or.inl ht⟩
    · exact ⟨hs, Or.inr hu⟩
```

`rintro` のパターンは証明を分解します。`⟨hs, ht | hu⟩` は論理積を 2 つの場合に分割し、その後論理和を 2 つの場合に分割します。証明は F1 の証明に 1 行ずつ続きます。ロジックが日常的な場合、第 7 章の戦術がそれを実行します。

```lean
example (α : Type) (s t u : Set α) : s ∩ (t ∪ u) = (s ∩ t) ∪ (s ∩ u) := by
  ext x
  simp only [Set.mem_inter_iff, Set.mem_union]
  tauto

example (α : Type) (s t : Set α) : (s ∪ t)ᶜ = sᶜ ∩ tᶜ := by
  ext x
  simp
```

最初の `simp only` はメンバーシップを `∧` と `∨` に変換し、`tauto` は残った命題論理のステートメントを証明します。ド・モルガンの法則に必要なのは `simp` だけです。 Mathlib には、これらの法則のそれぞれが補題として含まれています (例: `Set.inter_union_distrib_left` と `Set.compl_union`)。第 6 章では、それらを見つける方法を示します。

なぜ `Set.ext` が成り立つのでしょうか?セットは 1 つのフィールドを持つ構造体であるため、述語が等しい場合、2 つのセットは等しいことになります。 2 つの述語は、各 `x` で等しい場合に等しく、`x` での 2 つのステートメントは等しい場合に等しくなります。これら 2 つのステップは関数と命題の拡張性であり、セクション 8.7 のトピックです。 Lean は、`Set.ext` が 2 つの公理を使用していることを発見しました。

```lean
#print axioms Set.ext
```

```text
'Set.ext' depends on axioms: [propext, Quot.sound]
```

::: check chk:sfq-sets
1. `{x : ℕ | x < 5}` のタイプは何ですか?また定義上のステートメント `3 ∈ {x : ℕ | x < 5}` は何ですか?
2. Leanには `1` と `{1}` の両方を保持するセットがないのはなぜですか?
3. `ext x` で `s = t` と `s t : Set α` を達成した後の新しいゴールは何ですか?
:::
