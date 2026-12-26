---
title: リーンの証明
---

このセクションでは、Lean の章の証明をいくつか書きます。リストをゆっくり読み、各行を紙の校正刷りと比較します。今すぐ実行する必要はありません。 Lean では、戦術モードの証明は、`by` という単語の後のコマンド、戦術のリストです。それぞれの戦術によって、証明すべきことが変わります。

## 目標と背景

証明の各時点で、Leanは 2 つのことを示します。1 つはコンテキスト、つまりオブジェクトと仮説のリストで、もう 1 つは目標、つまりこれから証明しなければならないものです。ゴールは`⊢`の標識の後にあります。 @fig:pf-lean-goal は、2 つの偶数の整数の合計を示します。

::: figure fig:pf-lean-goal {fig=f1-lean-goal-view width=0.9}
Leanのコンテキストと目標。 (a) `intro` の後: 2 つの整数、2 つの仮説、および目標 `Even (m + n)`。 (b) 両方の仮説の `rcases` の後: 整数 $r$ と $s$、および $m$ と $n$ が置き換えられた目標。
:::

Lean 用の数学ライブラリである Mathlib には、`Even` と `Odd` という単語があります。 `Even n` は「$n = r + r$ を持つ $r$ がある」と書きますが、別の形式では $n = 2r$ になります。 @def:odd と同様に、`Odd n` を「$n = 2k + 1$ を持つ $k$ がある」と書き込みます。

## イントロ、rcase、およびexact

こちらはLeanの@prop:sum-of-odds-evenです。

```lean
example : ∀ m n : ℤ, Odd m → Odd n → Even (m + n) := by
  intro m n hm hn
  rcases hm with ⟨k, hk⟩
  rcases hn with ⟨l, hl⟩
  exact ⟨k + l + 1, by omega⟩
```

一行ずつ:

1. `intro m n hm hn` は「$m$ と $n$ を整数とし、奇数であると仮定する」です。それは、「すべての人のため」と目標の仮説をコンテキストに移します。
2. `rcases hm with ⟨k, hk⟩` は、「$m$ は奇数である」という仮説を分解します。それは証人`k`と事実`hk : m = 2 * k + 1`を与えます。これは「@def:oddにより、$m = 2k + 1$を持つ整数$k$が存在する」ということです。
3. 次の行では、$n$ に対して文字 `l` を使用して同じことを行います。Leanにも 2 文字 (@pit:pf-same-letter) が必要です。
4. `exact ⟨k + l + 1, by omega⟩` は、「$m + n$ は偶数である」という証人 $k + l + 1$ と、方程式 $m + n = (k + l + 1) + (k + l + 1)$ の証明を与えます。戦術 `omega` は、仮説 `hk` と `hl` から、整数に関するこの種の方程式と不等式を証明します。

`exact` という言葉はこう言っています。これが目標の完全な証拠です。証明が目標に適合しない場合、Lean はエラーを報告し、証明は受け入れられません。

## 適用する

戦術 `apply` は、結論が目標と一致する定理を使用します。残る目標は定理の仮説です。 Mathlib では、`Odd.mul` は、@prop:pf-odd-product と同様に、2 つの奇数の積が奇数であることを示します。

```lean
example (n : ℤ) (h : Odd n) : Odd (n * n) := by
  apply Odd.mul
  · exact h
  · exact h
```

`apply Odd.mul` の後には、要因ごとに 1 つずつ、`Odd n` と `Odd n` という 2 つの目標があります。各ドット `·` は 1 つの目標の証明を開始します。

## 事例

戦術 `rcases` も、「または」をケースに分割します。 Mathlib は @prop:even-or-odd が `Int.even_or_odd` であることを証明します。ここでは @prop:pf-consecutive-product と @fig:pf-cases-tree の 2 つのケースを示します。

```lean
example (n : ℤ) : Even (n * (n + 1)) := by
  rcases Int.even_or_odd n with ⟨k, hk⟩ | ⟨k, hk⟩
  · exact ⟨k * (2 * k + 1), by rw [hk]; ring⟩
  · exact ⟨(2 * k + 1) * (k + 1), by rw [hk]; ring⟩
```

バー `|` が 2 つのケースを分離します。最初のケースでは `hk : n = k + k`、2 番目のケースでは `hk : n = 2 * k + 1`。戦術 `rw [hk]` は、$n$ の代わりに `hk` の右辺を置き、`ring` は代数の規則によって方程式を証明します。

## 対偶と矛盾

戦術 `by_contra h` は矛盾による証明を開始します。目標の否定が `h` としてコンテキストに追加され、新しい目標は `False` になります。こちらが@prop:square-even-iffのハードな方向性です。

```lean
example (n : ℤ) (h : Even (n ^ 2)) : Even n := by
  by_contra hn
  rw [Int.not_even_iff_odd] at hn
  have h2 : Odd (n ^ 2) := hn.pow
  rw [← Int.not_even_iff_odd] at h2
  exact h2 h
```

2 行目は、@prop:even-or-odd が紙上で行うのと同様に、「$n$ は偶数ではない」を「$n$ は奇数」に変換します。 3 行目は、奇数の 2 乗が奇数であることを示しています。 4 行目でこれを「$n^2$ は偶数ではない」に変換し、最後の行で `h` と組み合わせて、$n^2$ が偶数であることを示します。ステートメントとその否定は合わせて `False` を証明します。

The theorem of @sec:proof-by-contradiction is in Mathlib as `irrational_sqrt_two`.そのステートメントは `Irrational √2` です。ここで、`Irrational x` は、$x$ がどの有理数にも等しくないことを意味します。 Mathlib での証明には、素数に関するより一般的な事実が使用されます。

## 反例

Lean における反例は否定の証明です。目標 `¬ ∀ n, ...` は、「これがすべての $n$ に当てはまる場合は、`False`」を意味します。したがって、このステートメントを仮定し、それを反例に適用します。

```lean
example : ¬ ∀ n : ℕ, Nat.Prime (n ^ 2 + n + 41) := by
  intro h
  have h40 := h 40
  norm_num at h40
```

Here `h 40` says that $40^2 + 40 + 41$ is prime.戦術 `norm_num` はこの数値を計算し、係数 41 を見つけて、`h40` を `False` に変換します。 This is @ex:pf-euler-fails in three lines.

::: check chk:pf-lean
1. 最初のリストで、`rcases hn with ⟨l, hl⟩` という行の後のコンテキストと目標は何ですか?
2. 最初のリストで、ステートメントを `Even (m - n)` に変更します。 Which line must also change, and how?
3. `apply` のリストで、`apply Odd.mul` の後にゴールが 2 つあるのはなぜですか?
:::
