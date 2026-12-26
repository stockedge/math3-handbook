---
title: 種類とセット
---

ZFC では、すべてがセットであり、それぞれ 2 つのセット $x$ および $y$ がステートメント $x \in y$ を与えます。Leanは別の方法で機能します。各用語には 1 つのタイプがあり、用語に関するステートメントはそのタイプに適合する必要があります。数値 `3 : ℕ` と実数 `π : ℝ` は異なる種類の項であり、`3 ∈ π` はまったくステートメントではありません。したがって、タイプは ZFC のセットではありません。日常の数学における「自然数」や「実数」のような、ある種の物体に近いものです。

## 述語としてのセット

Lean には依然として自然数のセットや実数のセットなどが必要です。 Mathlib は、タイプ `α` の `Set α` を、フィールドが 1 つある構造体として定義します。それは、`α` の述語、つまり、ステートメントのタイプである `α` から `Prop` までの関数です。コンストラクタ `Set.ofPred` は述語 `p` から集合を作り、`x ∈ A` は `A` の述語が `x` で与える文です。 @fig:stl-set-as-predicate はそのような関数として偶数の集合を示しています。

::: figure fig:stl-set-as-predicate {fig=f3-stl-set-as-predicate width=0.6}
`Prop` への関数としての $\mathbb{N}$ のサブセット。偶数のセットは、$n$ をステートメント `n % 2 = 0` に送信します。色付きのメンバーは、ステートメントが正しい番号です。
:::

```lean
example (p : ℕ → Prop) (n : ℕ) : n ∈ Set.ofPred p ↔ p n := Iff.rfl

def evens : Set ℕ := {n | n % 2 = 0}

example : 4 ∈ evens := show 4 % 2 = 0 from rfl

example : 3 ∉ evens := by simp [evens]
```

最初の行は、`Set.ofPred p` のメンバーが `n` と `p n` であることを示しています。 `Iff.rfl` が Lean に定義を明らかにするよう求める証拠です。セットビルダー表記 `{n | n % 2 = 0}` は、`n` を `n % 2 = 0` に送信する述語の `Set.ofPred` です。したがって、`4 ∈ evens` は `4 % 2 = 0` というステートメントであり、`rfl` はそれを計算によって証明します。 `3 ∉ evens` の場合、戦術 `simp` は `evens` を展開し、`3 % 2` を計算します。

## 操作

セットに対する操作は、一度に 1 点ずつのステートメントに対する操作です。

```lean
variable {α : Type} (A B C : Set α) (x : α)

example : x ∈ A ∩ B ↔ x ∈ A ∧ x ∈ B := Iff.rfl
example : x ∈ A ∪ B ↔ x ∈ A ∨ x ∈ B := Iff.rfl
example : x ∈ A \ B ↔ x ∈ A ∧ x ∉ B := Iff.rfl
example : x ∈ Aᶜ ↔ x ∉ A := Iff.rfl
example : A ⊆ B ↔ ∀ y, y ∈ A → y ∈ B := Iff.rfl
```

それぞれの証明は `Iff.rfl` です。定義上、2 つの辺は等しいです。交差は「and」、和集合は「or」、差分は「and not」、補数 `Aᶜ` は「not」です。 ZFC とは異なり、ここでは補数が意味を持ちます。これは、タイプ `Set α` のセットが固定タイプ `α` 内に存在するためです。

## 拡張性と冪集合

```lean
example (h : ∀ y, y ∈ A ↔ y ∈ B) : A = B := Set.ext h
example : A ∈ 𝒫 B ↔ A ⊆ B := Set.mem_powerset_iff A B
example : A ∩ (B ∪ C) = A ∩ B ∪ A ∩ C := Set.inter_union_distrib_left A B C
```

最初の例は、`Set α` の拡張性の公理 (@def:zfc-extensionality) です。Leanでは、それは定理 `Set.ext` であり、Leanの 2 つの公理、つまり値が等しい関数は等しい、および同等のステートメントは等しいということから導き出されます。冪集合 `𝒫 B` のタイプは `Set (Set α)` です。最後の例は分配法則で、Mathlib はすべての型に対して一度証明します。

## 型付きメンバーシップ

```lean
example : evens ∈ ({evens, Set.univ} : Set (Set ℕ)) := Or.inl rfl
example (s : Set ℕ) : s ∈ (Set.univ : Set (Set ℕ)) := trivial
```

自然数のセットのセットは `Set (Set ℕ)` 型を持ち、そのメンバーは自然数のセットです。タイプによってレベルが分離されます。タイプ `Set ℕ` のセットには数値が含まれますが、数値のセットは含まれないため、「$3 \in 3$ は?」などの質問が返されます。上がってこない。 F1、第 12 章は、`Set α` と `intro`、`exact`、および `ext` に関する事実を証明しました。このセクションでは、それらのセットが何であるかを説明します。価格は`α`各タイプにユニバーサルセット`Set.univ : Set α`が存在しますが、ZFCにはユニバーサルセット(@thm:zfc-no-universal-set)がありません。 2 つの事実は矛盾しません。`Set.univ` には `α` の条件のみが含まれます。

::: check chk:stl-types-sets
1. `{n | n % 3 = 0}` のタイプは何ですか?また定義上のステートメント `6 ∈ {n | n % 3 = 0}` は何ですか?
2. ZFC にはセットの補数がないのに、Leanはセットの補数 `Aᶜ` を形成できるのはなぜですか?
3. Leanで `evens ∈ evens` を書けますか?その理由、あるいはそうしない理由を述べてください。
:::
