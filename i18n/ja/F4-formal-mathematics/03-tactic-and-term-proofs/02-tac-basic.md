---
title: 基本的な戦術
---

この本の証明では、約 20 の戦術がほとんどの作業を行っています。このセクションでは、論理規則の順序でグループに分けて説明します。それぞれについて、目標と戦術が記述する用語の部分が変化します。この用語は、セクション 3.4 で説明されている `show_term` から来ています。ここではそれらを読むだけで十分です。

## イントロ、正確、適用

目標 $p \to r$ は関数を要求します。戦術 `intro hp` は、最初に `fun hp => ?m` を書き込み、`hp : p` をコンテキストに移動するため、新しい目標は `r` になります。戦術 `exact t` は、`t` がターゲットのタイプを持つ場合、用語 `t` でゴールを閉じます。戦術 `apply f` は逆方向に機能します。`f : q → r` でターゲットが `r` の場合、`f ?m` を書き込み、引数のゴール `q` を残します。

```lean
theorem F4.imp_trans (p q r : Prop) (hpq : p → q) (hqr : q → r) : p → r := by
  intro hp
  apply hqr
  apply hpq
  exact hp
```

`intro hp` 以降と `apply hqr` 以降の目標は次のとおりです。 @fig:tac-intro-apply は変化を示します。

```text
p q r : Prop
hpq : p → q
hqr : q → r
hp : p
⊢ r
p q r : Prop
hpq : p → q
hqr : q → r
hp : p
⊢ q
```

::: figure fig:tac-intro-apply {fig=f4-tac-intro-apply width=1.0}
`intro hp` および `apply hqr` の前後のゴール。変数 `p q r : Prop` は表示されていません。 `intro` は、矢印の左側をコンテキスト内に移動します。 `apply hqr` は、`hqr : q → r` の末尾 `r` をターゲットと一致させ、前提となる `q` を新しいゴールとして残します。
:::

`apply hpq` の後のゴールは `p` で、`exact hp` でゴールが終了します。この用語には、`intro` の `fun` と、各 `apply` のアプリケーションがあります。

```lean
#print F4.imp_trans
```

```text
theorem F4.imp_trans : ∀ (p q r : Prop), (p → q) → (q → r) → p → r :=
fun p q r hpq hqr hp => hqr (hpq hp)
```

`f` に複数の前提がある場合、`apply f` はターゲットから見つけることができない各前提に対して 1 つの目標を残します。つまり、`apply`は「$r$を証明するには、$r$で終わる定理の前提を証明すれば十分である」というF1のルールです。戦術 `intro` は、関数タイプでもあるため、目標 `∀ x, P x` にも機能します。`intro x` は、新しい変数 `x` と目標 `P x` を与えます。 `intro x hx` のように、一度に複数の名前を指定します。

## コンストラクター、改良して使用する

戦術 `constructor` は、適合するターゲット型の最初のコンストラクターを適用し、各引数の目標を残します。セクション 3.1 のように、`p ∧ q` では `And.intro ?left ?right` を書き込みます。 `p ↔ q` では、`Iff.intro` を書き込み、2 つの方向を残します。

戦術 `refine t` は穴のある `exact t` です。`t` の各 `?_` が新しい目標になります。したがって、`refine ⟨?_, ?_⟩` は、`constructor` が `p ∧ q` で行うことと同じことを行い、ゴールに `refine_1` および `refine_2` という名前を付けます。 `refine` を使用すると、用語の一部を指定し、残りを省略することができます。

戦術 `use w` は、証人 `w` とともにゴール `∃ x, P x` を証明します。ゴール`P w`から離れるが、まずは`rfl`でゴールを縮めようとする。ここで、ゴール `7 * 7 = 49` はすぐに閉じます。

```lean
example : ∃ n : ℕ, n * n = 49 := by
  use 7
```

この用語は `Exists.intro 7 (Eq.refl (7 * 7))`: 証人であり、`7 * 7` がそれ自体と等しいという証明であり、`7 * 7` は `49` に計算されるため、これがチェックされます。

## 仮説を分解する: 取得と rcase

仮説 `h : ∃ x, P x ∧ (Q x ∨ R x)` には、証人、`P x` の証明、および `∨` の証明の 3 つの部分が含まれています。パターンのある戦術 `obtain` は 1 行で分解します。パターン `⟨x, hp, hq | hr⟩` はパーツに名前を付け、バーは `∨` を 2 つのケースに分割します。

```lean
example (P Q R : ℕ → Prop) (h : ∃ x, P x ∧ (Q x ∨ R x)) :
    ∃ x, P x ∧ (R x ∨ Q x) := by
  obtain ⟨x, hp, hq | hr⟩ := h
  · exact ⟨x, hp, Or.inr hq⟩
  · exact ⟨x, hp, Or.inl hr⟩
```

@fig:tac-rcases-pattern が示すように、`obtain` の後には、`∨` の各側に 1 つずつ、合計 2 つのゴールがあります。

```text
case inl
P Q R : ℕ → Prop
x : ℕ
hp : P x
hq : Q x
⊢ ∃ x, P x ∧ (R x ∨ Q x)

case inr
P Q R : ℕ → Prop
x : ℕ
hp : P x
hr : R x
⊢ ∃ x, P x ∧ (R x ∨ Q x)
```

::: figure fig:tac-rcases-pattern {fig=f4-tac-rcases-pattern width=1.0}
パターン `⟨x, hp, hq | hr⟩` が `h : ∃ x, P x ∧ (Q x ∨ R x)` を分解する方法。括弧は、`∃` と `∧` を 3 つの部分に分割し、名前を付けます。バーは、`∨` を `inl` と `inr` という 2 つの目標に分割します。これらの目標は、最後の仮説のみが異なります。
:::

この用語では、次の 3 つのタイプのエリミネータが交互に使用されます。

```text
Try this:
  [apply] exact Exists.casesOn h fun x h =>
    And.casesOn h fun hp right =>
      Or.casesOn right (fun hq => Exists.intro x ⟨hp, Or.inr hq⟩) fun hr => Exists.intro x ⟨hp, Or.inl hr⟩
```

戦術 `rcases h with ⟨x, hp, hq | hr⟩` は `obtain` ラインと同じです。形式 `obtain ⟨x, hx⟩ := t` は、引数に適用される補題など、まだ仮説ではない項 `t` も分解します。

## 左、右、エクスファルソ

ゴール `p ∨ q` では、戦術 `left` は左側を選択し、`right` は右側を選択します。 `Or.inl ?m` と `Or.inr ?m` と書きます。どのようなゴールでも、`exfalso` はターゲットを `False` に変更します。`False` の証明が何かを証明するので、`False.elim ?m` と書き込みます。

```lean
example (p q : Prop) (hq : q) : p ∨ q := by
  right
  exact hq
example (p q : Prop) (hp : p) (hnp : ¬p) : q := by
  exfalso
  exact hnp hp
```

用語は `Or.inr hq` および `False.elim (hnp hp)` です。 2番目の証明では、`hnp : ¬p`は`p`の証明から`False`の証明までの関数なので、`hnp hp : False`になります。

## by_contra とプッシュ Not

戦術 `by_contra h` は矛盾による証明を開始します。ターゲットの否定を `h` として追加し、ターゲットを `False` にします。ここでは、それぞれの正の $\varepsilon$ より下の数値は最大でも $0$ であることが証明されています。

```lean
example (x : ℝ) (h : ∀ ε > 0, x ≤ ε) : x ≤ 0 := by
  by_contra hx
  push Not at hx
  have h2 := h (x / 2) (by linarith)
  linarith
```

`by_contra hx` の後の仮説は `hx : ¬x ≤ 0` です。戦術 `push Not at hx` は、否定の F1 ルールに従って否定を内側に押し込み、`hx : 0 < x` を与えます。

```text
x : ℝ
h : ∀ ε > 0, x ≤ ε
hx : ¬x ≤ 0
⊢ False
x : ℝ
h : ∀ ε > 0, x ≤ ε
hx : 0 < x
⊢ False
```

すると、`h` から $\varepsilon = x/2$ で `h2 : x ≤ x / 2` が得られ、`linarith` は $0 < x$ との矛盾を見つけます。

`by_contra` の用語は、ステートメントに決定手順がある場合は `Classical.byContradiction fun hx => ?m`、または `Decidable.byContradiction` です。ここで、古典的な論理によれば、`ℝ` の順序は 1 になります。この証明の残りの期間は長いです。 `show_term` は 200 行を出力しますが、そのほとんどすべてが `linarith` と `ring` が見つけたステップです。短期的な戦術は長期にわたって有効です。

## 専門化する、持つ、示す

戦術 `specialize h a` は、仮説 `h : ∀ x, P x` を `h : P a` に置き換えます。新しい項は記述されません。最後の項では、証明で `h` が使用される場所に `h a` が表示されます。

```lean
example (f : ℕ → ℕ) (h : ∀ n, f n = n + 1) : f 2 = 3 := by
  specialize h 2
  exact h
```

`specialize h 2` の後の仮説は `h : f 2 = 2 + 1` で、`2 + 1` は `3` まで計算されるため、`exact h` は目標 `f 2 = 3` を閉じます。用語は`h 2`です。

戦術 `have h : A := t` は仮説 `h : A` を証明 `t` とともに追加し、`have h : A := by tac` は仮説 1 を戦術証明とともに追加します。戦術 `show B` はターゲットを `B` に変更します。これは計算までのターゲットと同じである必要があります。これはリーダーのチェックであり、`B` がターゲットでない場合は失敗します。

```lean
example (a b : ℕ) (h1 : a ≤ b) (h2 : b ≤ a + 0) : a = b := by
  have h3 : b ≤ a := by simpa using h2
  show a = b
  omega
```

`show a = b` の代わりに `show b = a` を使用すると、Lean は停止します。

```text
error: `show` tactic failed, pattern
  b = a
is not definitionally equal to target
  a = b
```

## 症例と誘導

戦術 `cases n` は、`n` のタイプのコンストラクターで分割します。自然数の場合は、`zero` と `succ k` です。戦術 `induction n` も同じことを行い、`succ` の場合に帰納の仮説を追加します。この用語は、@sec:typ-recursion のリカーサーを適用したものです。 `#print` は、`Nat.rec` の形式である `Nat.recAux` を示します。 `induction n with` の形式では、各行にケースとその変数の名前が付けられます。

```lean
theorem F4.lt_two_pow (n : ℕ) : n < 2 ^ n := by
  induction n with
  | zero => norm_num
  | succ k ih =>
    rw [pow_succ]
    omega
```

`succ` の場合、書き換え前後の目標は次のとおりです。

```text
case succ
k : ℕ
ih : k < 2 ^ k
⊢ k + 1 < 2 ^ (k + 1)
case succ
k : ℕ
ih : k < 2 ^ k
⊢ k + 1 < 2 ^ k * 2
```

補題 `pow_succ` は $a^{n+1} = a^n \cdot a$ を示します。書き換え後、`omega` は `2 ^ k` を 1 つの未知の $y$ として認識します。 $k < y$ からは $k + 1 \le y$ が得られ、$y \ge 1$ からは $k + 1 < 2y$ が得られます。戦術 `cases` は、あらゆる帰納型と仮説にも機能します。`h : p ∨ q` に対する `cases h` は、`inl` と `inr` という 2 つのケースを与えます。

## 戦術とその条件

表には、このセクションの戦術とそれぞれの用語が記載されています。穴 `?m` が新しい目標です。

|戦術 |ゴール前 |用語の一部 |
| --- | --- | --- |
| `intro h` | `A → B` | |
| `exact t` | `A` | |
| `apply f` | `B`、`f : A → B`付き | |
| `constructor` | `A ∧ B` | |
| `refine ⟨?_, ?_⟩` | `A ∧ B` | |
| `use w` | `∃ x, P x` | |
| `obtain ⟨x, hx⟩ := h` |任意 | `Exists.casesOn h fun x hx => ?m` |
| `left`、`right` | | `Or.inl ?m`、`Or.inr ?m` |
| `exfalso` |任意 | `False.elim ?m` |
| `by_contra h` | `A` | |
| `specialize h a` |任意 | `h` の代わりに `h a` |
| `induction n` | `P n` | `Nat.rec`のアプリケーション |

`rw` と `calc` の戦術はセクション 3.5 にあり、`simp`、`linarith`、`omega` などの検索する戦術は第 7 章にあります。

::: check chk:tac-basic
1. `h : p → q → r` でターゲットが `r` の場合、`apply h` の後に残るゴールはどれですか?
2. ターゲットは`∃ n : ℕ, n + 2 = 5`です。 `use 3` は何を残しますか?
3. `h : (p ∧ q) ∨ r` を 2 つのケースに分解する `obtain` のパターンを作成します。
:::
