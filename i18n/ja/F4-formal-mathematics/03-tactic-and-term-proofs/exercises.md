---
title: 演習
---

::: exercise exr:tac-ten-facts {level=1 lean=true}
F1、第 1 章の各事実を 2 回証明します。1 回目は戦術モードで、もう 1 回目は `by` のない用語としてです。

```lean
example (p q : Prop) (hp : p) (hq : q) : q ∧ p := sorry
example (p q : Prop) (h : p ∧ q) : p := sorry
example (p q : Prop) (hp : p) : p ∨ q := sorry
example (p q : Prop) (h : p ∨ q) : q ∨ p := sorry
example (p q r : Prop) (h : p → q) (h' : q → r) : p → r := sorry
example (p q : Prop) (h : p → q) (hnq : ¬q) : ¬p := sorry
example (p : Prop) (hp : p) : ¬¬p := sorry
example (p q : Prop) : p ∧ q ↔ q ∧ p := sorry
example (P : ℕ → Prop) (h : ∀ n, P n) : P 5 := sorry
example (P Q : ℕ → Prop) (h : ∃ n, P n ∧ Q n) : ∃ n, Q n := sorry
```
:::

::: exercise exr:tac-read-state {level=1}
こちらが戦術状態です。

```text
case succ
k : ℕ
ih : 2 ∣ k * (k + 1)
⊢ 2 ∣ (k + 1) * (k + 1 + 1)
```

(a) この目標を達成したのはどの戦術ですか、またその声明は何ですか? (b) `ih` のタイプは何ですか?また、なぜそこにあるのでしょうか? (c) ゴールはいくつありますか? (d) `exact ih` はここで何をしますか?
:::

::: exercise exr:tac-intro-apply {level=1 lean=true}
`intro`、`apply`、`exact` のみを使用して各ステートメントを証明します。次に、`#print` で用語を出力し、その各部分を戦術と照合します。

```lean
theorem F4.ex_s (p q r : Prop) : (p → q → r) → (p → q) → p → r := sorry
theorem F4.ex_all (P Q : ℕ → Prop) (h : ∀ n, P n → Q n) (hP : ∀ n, P n) : ∀ n, Q n := sorry
theorem F4.ex_neg (p q : Prop) (h : p → ¬q) : q → ¬p := sorry
```
:::

::: exercise exr:tac-rcases {level=1 lean=true}
各ステートメントを 1 つの `obtain` とさらにいくつかの戦術で証明します。

```lean
example (P Q : ℕ → Prop) (h : ∃ x, P x ∧ Q x) : ∃ x, Q x ∧ P x := sorry
example (p q r : Prop) (h : (p ∧ q) ∨ (p ∧ r)) : p := sorry
example (h : ∃ n : ℕ, 0 < n ∧ n < 1) : False := sorry
```
:::

::: exercise exr:tac-show-term {level=2 lean=true}
各戦術ブロックの前に `show_term` を置き、そこに出力される用語を読みます。それぞれについて、各戦術が用語のどの部分を書いたかを言います。

```lean
example (p q : Prop) (h : p ∧ q) : q ∧ p := by
  obtain ⟨hp, hq⟩ := h
  exact ⟨hq, hp⟩
example (p q : Prop) (hq : q) : p → q := by
  intro _
  exact hq
example (p q : Prop) (h : p ∨ q) (hp : ¬p) : q := by
  rcases h with h1 | h2
  · exact absurd h1 hp
  · exact h2
example (n : ℕ) : n + 0 = n := by
  rfl
example (a b : ℕ) (h : a = b) : b = a := by
  rw [h]
```
:::

::: exercise exr:tac-calc {level=2 lean=true}
`calc` 連鎖を使用して各不等式を証明します。各ステップに独自の証明を与えます。

```lean
example (a b : ℝ) : (a + b) ^ 2 ≤ 2 * (a ^ 2 + b ^ 2) := sorry
example (a b : ℝ) (ha : 0 ≤ a) (h : a ≤ b) : a ^ 3 ≤ b ^ 3 := sorry
```
:::

::: exercise exr:tac-ext {level=2 lean=true}
交差点のプリイメージがプリイメージの交差点であるという F1、第 5 章のステートメントを証明します。 `ext x` から始めて、`constructor` および `rintro` を使用します。

```lean
example (f : ℕ → ℕ) (A B : Set ℕ) : f ⁻¹' (A ∩ B) = f ⁻¹' A ∩ f ⁻¹' B := sorry
```
:::

::: exercise exr:tac-rw-term {level=2 lean=true}
`Eq.mpr` と `congrArg` を使用する用語を使用し、戦術を使用せずに、次のステートメントを証明してください。次に、それを `rw [h]` で証明し、その項を `show_term` が出力する項と比較します。

```lean
example (a b : ℕ) (h : a = b) : a * 2 = b * 2 := sorry
```
:::

::: exercise exr:tac-structure {level=2 lean=true}
以下の証明は正しいですが、その構造は見えません。フォーカスドットで書き直します。次に、それを `match` という用語として書きます。

```lean
example (p q r : Prop) (h : p ∧ (q ∨ r)) : (p ∧ q) ∨ (p ∧ r) := by
  obtain ⟨hp, hq | hr⟩ := h
  left
  exact ⟨hp, hq⟩
  right
  exact ⟨hp, hr⟩
```
:::

::: exercise exr:tac-term-or-tactic {level=2 lean=true}
最初の証明を戦術モードで書き、2 番目の証明を用語として書きます。それぞれどちらの形式がより明確ですか?またその理由は何ですか?

```lean
example (p q r : Prop) : (p ∧ q → r) → p → q → r :=
  fun h hp hq => h ⟨hp, hq⟩
example (P : ℕ → Prop) (h : ∀ n, P n → P (n + 1)) (h0 : P 0) : P 2 := by
  apply h
  apply h
  exact h0
```
:::

::: exercise exr:tac-push-neg {level=3 lean=true}
`by_contra` と `push Not` で証明します。各 $\varepsilon > 0$ に対して最大 $y + \varepsilon$ である実数 $x$ は、最大 $y$ です。 F1 と同様に、最初に証明を紙に書きます。

```lean
example (x y : ℝ) (h : ∀ ε > 0, x ≤ y + ε) : x ≤ y := sorry
```
:::

::: exercise exr:tac-odd-sum {level=3 lean=true}
最初の $n$ 奇数の和について、第 7 章 F1 の公式を帰納法で証明します。 @fig:tac-goal-tree のように、証明の目標のツリーを描きます。

```lean
theorem F4.odd_sum (n : ℕ) : ∑ i ∈ Finset.range n, (2 * i + 1) = n ^ 2 := sorry
```
:::

::: exercise exr:tac-bernoulli {level=3 lean=true}
$n$ に関する帰納法により、$x \ge -1$ に対するベルヌーイの不等式 $1 + nx \le (1 + x)^n$ を証明します。誘導のステップを `calc` チェーンとして記述します。

```lean
theorem F4.bernoulli (x : ℝ) (hx : -1 ≤ x) (n : ℕ) : 1 + n * x ≤ (1 + x) ^ n := sorry
```
:::

::: exercise exr:tac-axioms {level=3 lean=true}
Lean と Mathlib のこれら 5 つの定理に対して `#print axioms` を実行します。それぞれについて、どの公理が使用されているかを述べ、その証明にそれらが必要かどうかの理由を述べてください。

```lean
#print axioms Nat.mul_comm
#print axioms Finset.sum_range_succ
#print axioms Nat.exists_infinite_primes
#print axioms funext
#print axioms Set.ext
```
:::

::: exercise exr:tac-diaconescu {level=4 lean=true source=diaconescu1975}
ディアコネスクの議論により、Leanの公理から除外された中間を証明します。 `x : Prop` の場合、`U x` を `x = True ∨ p`、`V x` を `x = False ∨ p` とします。どちらも一部の `x` に当てはまります。そのため、`Classical.choose` は、`U u` を含む `u` と、`V v` を含む `v` を選択します。 (a) 2 つの事実から `u ≠ v ∨ p` を示します。 (b) `p` は `funext` と `propext` により `U = V` を与え、したがって `u = v` を与えることを示します。 (c) `p ∨ ¬p` を締結します。証明に 3 つの公理が使用されていることを `#print axioms` で確認してください。

```lean
theorem F4.em' (p : Prop) : p ∨ ¬p := sorry
```
:::

::: exercise exr:tac-native-decide {level=4 lean=true source=demoura2021}
`Nat.Prime 1000003` を `native_decide` および `norm_num` で証明し、2 つの証明の `#print axioms` の出力を比較します。次に、`decide` を試してください。 `decide` で何が問題になるのか、およびカーネルが `native_decide` 自体で証明をチェックできない理由を説明してください。 `native_decide` による証明を受け入れるには何を信頼する必要がありますか?
:::

::: exercise exr:tac-goal-engine {level=2 compute=true}
`examples/F4/goals` のエンジンには、戦術 `Intro`、`Apply`、`Split`、`Exact` があります。タイプがターゲットである仮説で最初の目標を閉じ、仮説がない場合は失敗する戦術 `Assumption` を追加します。これを使用して $(p \times q) \to p \to p$ を証明し、項を `stlc.Check` で確認します。なぜエンジンは `Assumption` が正しいという証明を必要としないのですか?
:::
