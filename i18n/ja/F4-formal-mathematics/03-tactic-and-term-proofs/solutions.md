---
title: ソリューション
---

## 小切手の答え

::: answer chk:tac-state
1. 2 つ: `?left : p` と `?right : q`、`And.intro ?left ?right` の引数。それぞれには `p q : Prop`、`hp : p`、`hq : q` というコンテキストがあり、Leanではそれらが `case left` および `case right` として表示されます。
2. エラーです。 `exact` は主な目標である `p` に基づいて動作し、`hq` のタイプは `q` です。 Lean は、`hq` が適合する別の目標を探しません。
3. ステートメントは `∀ (p q : Prop), p → q → p ∧ q` で、証明項は `p`、`q`、`hp`、および `hq` の関数です。ゴールのコンテキストには、その場所で用語が使用できるあらゆるタイプの名前がリストされるため、タイプ `Prop` の変数も含まれます。
:::

::: answer chk:tac-basic
1. 2 つのゴール、`p` と `q`、この順序: `apply h` は `h ?m₁ ?m₂` を書き込みます。
2. 何もありません。 `use 3` はゴール `3 + 2 = 5` を離れ、`rfl` を試行します。これは、`3 + 2` が `5` を計算するためです。
3. `obtain ⟨hp, hq⟩ | hr := h`。左側のケースではバーが `∨` を分割し、ブラケットが `∧` を分割します。
:::

::: answer chk:tac-terms
1. `fun h => Or.inl h.1`。
2. 予想されるタイプ `∃ n : ℕ, n > 3` では、`Exists.intro x hx` になります。ここで、`hx : x > 3`: 証明です。 `{n : ℕ // n > 3}` の場合、それは `Subtype.mk x hx` です。`Type` の型の項である $3$ を上回る証明を持つ自然数です。
3. 期待通りのタイプから。Leanは、証人 `(x + y) / 2` とともに、`∃ z, x < z ∧ z < y` に対する括弧書きを詳しく説明します。したがって、2 番目の部分は `x < (x + y) / 2 ∧ (x + y) / 2 < y` 型を持つ必要があり、最初の `by` ブロックはその左半分を取得します。
:::

::: answer chk:tac-translate
1. どこにもない。 `assumption` は仮説を試し、最初のゴールは `hp`、2 番目のゴールは `hq` であることがわかりました。見つかった仮説のみが用語に含まれます。
2. 検索には時間がかかるため、Lean はファイルをチェックするたびに検索を再度実行します。この提案では補題にも名前を付けているため、読者はそのステップの理由がわかります。そして、Mathlib の新しいバージョンでは、検索で別の補題が見つかるか、まったく見つからない可能性があります。
3. ゴールは `p` と `r` の順です。括弧は`⟨?_, ⟨hq, ?_⟩⟩`を表します。
:::

::: answer chk:tac-rewrite
1. 動機は `fun _a => f _a = f (2 * a)` で、新しい目標は `f (2 * a) = f (2 * a)` で、`rfl` が終了します。
2. `rw [h]` はゴールの左側 `x` を探しますが、ゴールには `x` がないため、書き換えはエラーで失敗します。 `rw [← h]` は `y` を `x` に書き換え、目標は `x + 1 = 3` になります。
3. `a < d`。 `=` ステップと `≤` ステップの間の `<` ステップにより、チェーンは `<` になります。
:::

::: answer chk:tac-structure
1. `have` では、事実が最初にあり、使用はその後にあります。

```lean
example (n : ℕ) (h : 3 ≤ n) : 9 ≤ n ^ 2 := by
  have h' : 3 * 3 ≤ n * n := Nat.mul_le_mul h h
  rw [sq]
  exact h'
```

2. `constructor <;> assumption` は、`constructor` が作成した各ゴールに対して `assumption` を実行します。 `constructor; assumption` では、新しいラインのように `;` は 2 つの戦術を分離するだけなので、`assumption` は最初のゴールに作用し、2 番目のゴールはオープンのままになります。
3. `h : Even ((2 * k + 1) ^ 2)`。パターン `rfl` は、すべての仮説と目標で `n` の代わりに `2 * k + 1` を置きます。
:::

::: answer chk:tac-kernel
1. この戦術は用語を構築し、宣言が終了したときにカーネルがそれをチェックします。チェックは失敗し、Lean は宣言時にエラーを報告し、定理は環境に入りません。このバグは、誤った定理ではなく、証明の失敗を犠牲にします。
2. 間違った用語にはタイプがある可能性がありますが、タイプは間違っています。 `Trust` という用語は、$p \to q \to r$ の証明ではなく、$p \to q \to q$ の証明です。用語に型があるかどうかだけを尋ねるチェックでは、別のステートメントの証明が受け入れられます。
3. いいえ。`#print axioms` には証明で使用されるすべての補題の公理がリストされており、構成的な証明が存在する場合には 1 つの補題を選択して使用できます。 `F4.prime_97` は `decide` による計算ですが、そのリストには `Classical.choice` が含まれています。これは素数に関する Mathlib の補題から来ています。このリストには、この証明が何を使用するかが記載されており、ステートメントの各証明が何を使用しなければならないかは記載されていません。
:::

## ソリューション

::: solution exr:tac-ten-facts
戦術モードでは:

```lean
example (p q : Prop) (hp : p) (hq : q) : q ∧ p := by
  constructor
  · exact hq
  · exact hp
example (p q : Prop) (h : p ∧ q) : p := by
  obtain ⟨hp, _⟩ := h
  exact hp
example (p q : Prop) (hp : p) : p ∨ q := by
  left
  exact hp
example (p q : Prop) (h : p ∨ q) : q ∨ p := by
  rcases h with hp | hq
  · right
    exact hp
  · left
    exact hq
example (p q r : Prop) (h : p → q) (h' : q → r) : p → r := by
  intro hp
  exact h' (h hp)
example (p q : Prop) (h : p → q) (hnq : ¬q) : ¬p := by
  intro hp
  exact hnq (h hp)
example (p : Prop) (hp : p) : ¬¬p := by
  intro hnp
  exact hnp hp
example (p q : Prop) : p ∧ q ↔ q ∧ p := by
  constructor
  · rintro ⟨hp, hq⟩
    exact ⟨hq, hp⟩
  · rintro ⟨hq, hp⟩
    exact ⟨hp, hq⟩
example (P : ℕ → Prop) (h : ∀ n, P n) : P 5 := by
  exact h 5
example (P Q : ℕ → Prop) (h : ∃ n, P n ∧ Q n) : ∃ n, Q n := by
  obtain ⟨n, _, hq⟩ := h
  exact ⟨n, hq⟩
```

用語として:

```lean
example (p q : Prop) (hp : p) (hq : q) : q ∧ p := ⟨hq, hp⟩
example (p q : Prop) (h : p ∧ q) : p := h.1
example (p q : Prop) (hp : p) : p ∨ q := Or.inl hp
example (p q : Prop) (h : p ∨ q) : q ∨ p := h.elim Or.inr Or.inl
example (p q r : Prop) (h : p → q) (h' : q → r) : p → r := fun hp => h' (h hp)
example (p q : Prop) (h : p → q) (hnq : ¬q) : ¬p := fun hp => hnq (h hp)
example (p : Prop) (hp : p) : ¬¬p := fun hnp => hnp hp
example (p q : Prop) : p ∧ q ↔ q ∧ p :=
  ⟨fun ⟨hp, hq⟩ => ⟨hq, hp⟩, fun ⟨hq, hp⟩ => ⟨hp, hq⟩⟩
example (P : ℕ → Prop) (h : ∀ n, P n) : P 5 := h 5
example (P Q : ℕ → Prop) (h : ∃ n, P n ∧ Q n) : ∃ n, Q n :=
  let ⟨n, _, hq⟩ := h
  ⟨n, hq⟩
```

4 番目の項では、`Or.elim` を 2 つの注入を別の順序で使用します。前期では、`obtain`の代わりにパターン付きの`let`が登場します。
:::

::: solution exr:tac-read-state
(a) 戦術 `induction n with`、`succ k ih` の場合。ステートメントは `∀ n : ℕ, 2 ∣ n * (n + 1)` で、目標は `k + 1` のステートメントです。 (b) `ih` のタイプは、`k` のステートメントです。これは帰納法仮説です。リカーサのステップは、引数として `k` の証明を取得します。 (c) 1 つの目標、`succ` のケース。ケース `zero` が閉じられているか、`induction n with` の独自のブロック内にあり、Leanはカーソルが存在するブロックのゴールのみを表示します。 (d) 失敗します。 `ih` のタイプは約 `k * (k + 1)` で、目標は約 `(k + 1) * (k + 1 + 1)` であり、2 つのタイプは定義的には等しくありません。証明では、まず目標を合計として書き込みます。

```lean
example (n : ℕ) : 2 ∣ n * (n + 1) := by
  induction n with
  | zero => simp
  | succ k ih =>
    have h : (k + 1) * (k + 1 + 1) = k * (k + 1) + 2 * (k + 1) := by ring
    rw [h]
    exact dvd_add ih (dvd_mul_right 2 _)
```
:::

::: solution exr:tac-intro-apply
```lean
theorem F4.ex_s (p q r : Prop) : (p → q → r) → (p → q) → p → r := by
  intro hpqr hpq hp
  apply hpqr
  · exact hp
  · apply hpq
    exact hp
#print F4.ex_s
theorem F4.ex_all (P Q : ℕ → Prop) (h : ∀ n, P n → Q n) (hP : ∀ n, P n) : ∀ n, Q n := by
  intro n
  apply h
  exact hP n
#print F4.ex_all
theorem F4.ex_neg (p q : Prop) (h : p → ¬q) : q → ¬p := by
  intro hq hp
  apply h hp
  exact hq
#print F4.ex_neg
```

```text
theorem F4.ex_s : ∀ (p q r : Prop), (p → q → r) → (p → q) → p → r :=
fun p q r hpqr hpq hp => hpqr hp (hpq hp)
theorem F4.ex_all : ∀ (P Q : ℕ → Prop), (∀ (n : ℕ), P n → Q n) → (∀ (n : ℕ), P n) → ∀ (n : ℕ), Q n :=
fun P Q h hP n => h n (hP n)
theorem F4.ex_neg : ∀ (p q : Prop), (p → ¬q) → q → ¬p :=
fun p q h hq hp => h hp hq
```

`F4.ex_s` では、`intro` は `fun hpqr hpq hp =>` を書き込み、`apply hpqr` は `hpqr ?_ ?_` を書き込み、最初の `exact` は最初の穴を `hp` で埋め、`apply hpq` とその `exact` は 2 番目の穴を `hpq hp` で埋めました。 `F4.ex_neg` では、ゴール `¬p` は `p → False` であるため、`intro` は `hp` も受け取り、`apply h hp` は `q` タイプのホールを持つ `h hp ?_` を書き込みます。
:::

::: solution exr:tac-rcases
```lean
example (P Q : ℕ → Prop) (h : ∃ x, P x ∧ Q x) : ∃ x, Q x ∧ P x := by
  obtain ⟨x, hp, hq⟩ := h
  exact ⟨x, hq, hp⟩
example (p q r : Prop) (h : (p ∧ q) ∨ (p ∧ r)) : p := by
  obtain ⟨hp, _⟩ | ⟨hp, _⟩ := h
  · exact hp
  · exact hp
example (h : ∃ n : ℕ, 0 < n ∧ n < 1) : False := by
  obtain ⟨n, h0, h1⟩ := h
  omega
```

最後の証明では、`omega` は、自然数 $n$ が $0 < n$ と $n < 1$ を持たないことを発見します。第 7 章では、これがどのように行われるかを説明します。
:::

::: solution exr:tac-show-term
Lean はこれら 5 つの用語を出力します。

```text
Try this:
  [apply] exact And.casesOn h fun hp hq => ⟨hq, hp⟩
Try this:
  [apply] exact fun a => hq
Try this:
  [apply] exact Or.casesOn h (fun h1 => absurd h1 hp) fun h2 => h2
Try this:
  [apply] exact Eq.refl (n + 0)
Try this:
  [apply] exact Eq.mpr (id (congrArg (fun _a => b = _a) h)) (Eq.refl b)
```

(1) `obtain` は `And.casesOn h fun hp hq =>` を書き込み、`exact` はペアを書き込みました。 (2) `intro _` は Lean が作成した名前で `fun a =>` を書き込み、`exact` は `hq` を書き込みました。 (3) `rcases` は `Or.casesOn h` と 2 つの関数を記述し、各 `exact` は 1 つの関数の本体を記述しました。 (4) `rfl` が `Eq.refl (n + 0)` を書き込みました。`n + 0` が `n` に縮小されるため、カーネルはそれを受け入れます。 (5) `rw [h]` が全期間を書きました。動機は `fun _a => b = _a` で、書き換え後、ゴール `b = b` は `Eq.refl b` によって閉じられました。
:::

::: solution exr:tac-calc
```lean
example (a b : ℝ) : (a + b) ^ 2 ≤ 2 * (a ^ 2 + b ^ 2) := by
  calc (a + b) ^ 2 = 2 * (a ^ 2 + b ^ 2) - (a - b) ^ 2 := by ring
    _ ≤ 2 * (a ^ 2 + b ^ 2) := by
      have h := sq_nonneg (a - b)
      linarith
example (a b : ℝ) (ha : 0 ≤ a) (h : a ≤ b) : a ^ 3 ≤ b ^ 3 := by
  have hb : 0 ≤ b := ha.trans h
  calc a ^ 3 = a * a * a := by ring
    _ ≤ b * b * b := by gcongr
    _ = b ^ 3 := by ring
```

2 番目の証明では、2 つの不等式の積は負ではない因子に対してのみ成立するため、`gcongr` にはステップに $0 \le b$ と $0 \le b \cdot b$ が必要です。 `have hb` の行がないと、これら 2 つのサイド ゴールが空いたままになります。
:::

::: solution exr:tac-ext
```lean
example (f : ℕ → ℕ) (A B : Set ℕ) : f ⁻¹' (A ∩ B) = f ⁻¹' A ∩ f ⁻¹' B := by
  ext x
  constructor
  · rintro ⟨ha, hb⟩
    exact ⟨ha, hb⟩
  · rintro ⟨ha, hb⟩
    exact ⟨ha, hb⟩
```

`ext x` の次の目標は `x ∈ f ⁻¹' (A ∩ B) ↔ x ∈ f ⁻¹' A ∩ f ⁻¹' B` です。両側は `f x ∈ A ∧ f x ∈ B` に展開されるため、2 つの方向は同じ証明になります。 F1 の紙上の証明には同じ 2 つの方向があります。
:::

::: solution exr:tac-rw-term
```lean
example (a b : ℕ) (h : a = b) : a * 2 = b * 2 :=
  Eq.mpr (congrArg (fun x => x * 2 = b * 2) h) rfl
example (a b : ℕ) (h : a = b) : a * 2 = b * 2 := by
  show_term rw [h]
```

```text
Try this:
  [apply] exact Eq.mpr (id (congrArg (fun _a => _a * 2 = b * 2) h)) (Eq.refl (b * 2))
```

2 つの用語は同じ動機を持ち、変数には別の名前が付けられています。 `rw` の期間には追加の `id` があり、`rfl` の代わりに `Eq.refl (b * 2)` を使用してゴール `b * 2 = b * 2` を閉じます。
:::

::: solution exr:tac-structure
```lean
example (p q r : Prop) (h : p ∧ (q ∨ r)) : (p ∧ q) ∨ (p ∧ r) := by
  obtain ⟨hp, hq | hr⟩ := h
  · left
    exact ⟨hp, hq⟩
  · right
    exact ⟨hp, hr⟩
example (p q r : Prop) (h : p ∧ (q ∨ r)) : (p ∧ q) ∨ (p ∧ r) :=
  match h with
  | ⟨hp, .inl hq⟩ => .inl ⟨hp, hq⟩
  | ⟨hp, .inr hr⟩ => .inr ⟨hp, hr⟩
```

点は、`obtain` が 2 つのゴールを決めたこと、およびそれぞれのケースに 2 つの行の証明があることを示しています。 `match` は同じ 2 つのケースをパターンとして示しています。
:::

::: solution exr:tac-term-or-tactic
```lean
example (p q r : Prop) : (p ∧ q → r) → p → q → r := by
  intro h hp hq
  exact h ⟨hp, hq⟩
example (P : ℕ → Prop) (h : ∀ n, P n → P (n + 1)) (h0 : P 0) : P 2 :=
  h 1 (h 0 h0)
```

最初のステートメントの用語は短く、すべての証明を 1 行で述べています。つまり、ペアを作成し、それに `h` を適用します。 2 番目の期間も短いですが、読者は `apply` が統合によって見つけた引数 `1` と `0` を見つけなければなりません。このようなステップの長いチェーンの場合、各ステップに目標が示されているため、戦術証明が読みやすくなります。
:::

::: hint exr:tac-push-neg
`push Not` の後の仮説は `y < x` です。 `h`を隙間の半分の$(x - y)/2$に適用します。
:::

::: solution exr:tac-push-neg
理論上: $x > y$ と仮定します。 $\varepsilon = (x - y)/2 > 0$にしましょう。次に、$x \le y + (x - y)/2$、したがって $x - y \le (x - y)/2$、そしてこれは $x - y > 0$ では false です。

```lean
example (x y : ℝ) (h : ∀ ε > 0, x ≤ y + ε) : x ≤ y := by
  by_contra hxy
  push Not at hxy
  have h1 := h ((x - y) / 2) (by linarith)
  linarith
```

最初の `linarith` は `hxy` から $(x - y)/2 > 0$ を証明し、2 つ目は `hxy` と `h1` の矛盾を見つけます。
:::

::: solution exr:tac-odd-sum
```lean
theorem F4.odd_sum (n : ℕ) : ∑ i ∈ Finset.range n, (2 * i + 1) = n ^ 2 := by
  induction n with
  | zero => simp
  | succ k ih =>
    rw [Finset.sum_range_succ, ih]
    ring
```

ツリーの形状は@fig:tac-goal-treeと同じです。 `induction` が 2 ゴールを決めます。 `simp` は、合計が空のケース `zero` を閉じます。 `succ` の場合、書き換えによりゴールが `k ^ 2 + (2 * k + 1) = (k + 1) ^ 2` に変わり、`ring` でゴールが閉じられます。
:::

::: hint exr:tac-bernoulli
このステップでは、帰納法の仮説に $1 + x \ge 0$ を掛けます。追加項 $k x^2$ は負ではありません。
:::

::: solution exr:tac-bernoulli
```lean
theorem F4.bernoulli (x : ℝ) (hx : -1 ≤ x) (n : ℕ) : 1 + n * x ≤ (1 + x) ^ n := by
  induction n with
  | zero => simp
  | succ k ih =>
    have h1 : 0 ≤ 1 + x := by linarith
    have h2 : 0 ≤ (k : ℝ) * x ^ 2 := by positivity
    calc 1 + ((k + 1 : ℕ) : ℝ) * x ≤ (1 + k * x) * (1 + x) := by
          push_cast
          nlinarith
      _ ≤ (1 + x) ^ k * (1 + x) := by gcongr
      _ = (1 + x) ^ (k + 1) := by ring
```

最初のステップは $1 + (k+1)x \le 1 + (k+1)x + kx^2 = (1 + kx)(1 + x)$ です。 `push_cast` は、`k + 1` のキャストを `ℝ` の `k + 1` に変換し、`nlinarith` は `h2` を使用します。 2 番目のステップでは、`ih` に $1 + x$ を乗算し、`gcongr` はサイド ゴールに `h1` を使用します。
:::

::: solution exr:tac-axioms
```lean
#print axioms Nat.mul_comm
#print axioms Finset.sum_range_succ
#print axioms Nat.exists_infinite_primes
#print axioms funext
#print axioms Set.ext
```

```text
'Nat.mul_comm' does not depend on any axioms
'Finset.sum_range_succ' depends on axioms: [propext, Classical.choice, Quot.sound]
'Nat.exists_infinite_primes' depends on axioms: [propext, Classical.choice, Quot.sound]
'funext' depends on axioms: [Quot.sound]
'Set.ext' depends on axioms: [propext, Quot.sound]
```

`Nat.mul_comm` は定義からの帰納による証明なので、公理は必要ありません。 `funext` は、`Quot.sound` から証明されたLeanの定理です。つまり、関数は、等しい値の関係の下ではそのクラスと同じです。 `Set.ext` は述語に `funext` を使用し、2 つの同等の命題を等しくするために `propext` を使用します。他の 2 つは、どこかで `Classical.choice` を使用する Mathlib の補題を使用します。選択肢のないそれぞれの証明が存在しますが、`#print axioms` は、@chk:tac-kernel と同様に、この証明が何を使用するかを示します。
:::

::: hint exr:tac-diaconescu
(a) の場合、`U u` と `V v` の両方を分割します。 `u = True` と `v = False` の場合は、`u ≠ v`。他のそれぞれのケースでは、`p` が成り立ちます。 (b) については、`U = V` 以降、`Classical.choose` の 2 つの項は証明のみが異なり、1 つの命題の 2 つの証明は等しいです。
:::

::: solution exr:tac-diaconescu
```lean
theorem F4.em' (p : Prop) : p ∨ ¬p := by
  let U (x : Prop) : Prop := x = True ∨ p
  let V (x : Prop) : Prop := x = False ∨ p
  have exU : ∃ x, U x := ⟨True, Or.inl rfl⟩
  have exV : ∃ x, V x := ⟨False, Or.inl rfl⟩
  have u_def : U (Classical.choose exU) := Classical.choose_spec exU
  have v_def : V (Classical.choose exV) := Classical.choose_spec exV
  have not_uv_or_p : Classical.choose exU ≠ Classical.choose exV ∨ p := by
    rcases u_def with hut | hp
    · rcases v_def with hvf | hp
      · left
        rw [hut, hvf]
        exact true_ne_false
      · exact Or.inr hp
    · exact Or.inr hp
  have p_implies_uv : p → Classical.choose exU = Classical.choose exV := by
    intro hp
    have hpred : U = V := by
      funext x
      exact propext ⟨fun _ => Or.inr hp, fun _ => Or.inr hp⟩
    have h₀ : ∀ eU eV, @Classical.choose _ U eU = @Classical.choose _ V eV := by
      rw [hpred]
      intros
      rfl
    exact h₀ _ _
  rcases not_uv_or_p with hne | hp
  · exact Or.inr (fun hp => hne (p_implies_uv hp))
  · exact Or.inl hp
#print axioms F4.em'
```

```text
'F4.em'' depends on axioms: [propext, Classical.choice, Quot.sound]
```

(b) では、`rw [hpred]` は、ステートメント `h₀` の `U` を `V` に変換します。これは、`eU` および `eV` のすべての証明に関するものです。その後、両側は `∃ x, V x` の 2 つの証明を持つ `V` の `Classical.choose` となり、証明の定義上の同等性により `rfl` がゴールを閉じます。 (c) の場合: `u ≠ v` の場合、`p` は `u = v` を与えるため、`p` は失敗します。 Lean 自身の `Classical.em` の証明も同じ計画に従っています。
:::

::: solution exr:tac-native-decide
```lean
theorem F4.prime_nd : Nat.Prime 1000003 := by native_decide
theorem F4.prime_nn : Nat.Prime 1000003 := by norm_num
#print axioms F4.prime_nd
#print axioms F4.prime_nn
```

```text
'F4.prime_nd' depends on axioms: [propext, Classical.choice, Quot.sound, F4.prime_nd._native.native_decide.ax_1_1]
'F4.prime_nn' depends on axioms: [propext, Classical.choice, Quot.sound]
```

`decide` を使用すると、Leanは次のように停止します。

```text
error: maximum recursion depth has been reached
use `set_option maxRecDepth <num>` to increase limit
use `set_option diagnostics true` to get diagnostic information
```

`decide` は、定義上の等価性のルールに従って、素数のテストを `true` に減らすようにカーネルに要求します。テストでは、多くの約数を 1 つずつ試します。各ステップはカーネルの観点から見ると遅く、リダクションは再帰の限界を超えています。 `native_decide` はテストをマシンコードにコンパイルして実行します。カーネルはその実行をチェックできません。カーネルは新しい公理 (ここでは `F4.prime_nd._native.native_decide.ax_1_1`) のみを認識します。これは、テストで `true` が得られたことを示しています。証明を受け入れるには、Lean のコンパイラー、それが呼び出すコード、およびマシンを信頼する必要があります。 `norm_num` は Mathlib の補題と算術の小さなステップから証明を構築し、カーネルはそのすべてをチェックします。したがって、そのリストには通常の公理が 3 つだけ含まれています。
:::

::: solution exr:tac-goal-engine
この戦術は、Leanの `assumption` と同様に、仮説を最後から最初に検索します。

```go file=examples/F4/goals/goals.go region=assumption
// Assumption closes the first goal with a hypothesis whose type is the
// target. It searches the context from the last hypothesis to the first.
func (s *State) Assumption() error {
    g, err := s.first()
    if err != nil {
        return err
    }
    for i := len(g.Hyps) - 1; i >= 0; i-- {
        if stlc.Equal(g.Hyps[i].Type, g.Target) {
            s.fill[g.Hole] = stlc.Var(g.Hyps[i].Name)
            s.Goals = s.Goals[1:]
            return nil
        }
    }
    return fmt.Errorf("assumption: no hypothesis has type %s", g.Target)
}
```

```go file=examples/F4/goals/goals_test.go region=assumption-run
target := stlc.Arrow(stlc.Prod(p, q), stlc.Arrow(p, p))
s := Start(target)
s.Intro("h")
s.Intro("hp")
err := s.Assumption()
term, _ := s.Term()
a, _ := stlc.Check(stlc.Context{}, term)
fmt.Println(err, Show(term), stlc.Equal(a, target))
```

```text
<nil> fun h => fun hp => hp true
```

最後のステップで用語が `stlc.Check` でチェックされるため、エンジンは `Assumption` が正しいという証明を必要としません。 `Assumption` がホールに間違った名前を入力すると、@sec:tac-kernel のテスト `trust` のように、チェックが失敗するか、別のタイプが与えられます。
:::
