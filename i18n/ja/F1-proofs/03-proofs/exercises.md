---
title: 演習
---

::: exercise exr:pf-parity-facts {level=1}
$m$ と $n$ を整数とします。 Prove each statement from @def:even and @def:odd.

1. $m$ が偶数の場合、$mn$ も偶数になります。
2. $m$ が偶数で、$n$ が奇数の場合、$m + n$ は奇数になります。
3. If $n$ is odd, then $n + 1$ is even.
4. $m$ と $n$ が奇数の場合、$m - n$ は偶数です。
5. $n$ が偶数の場合、$-n$ も偶数になります。
:::

::: exercise exr:pf-odd-square {level=1}
@prop:pf-odd-product を使わずに、奇数の整数の 2 乗が奇数であることを直接証明します。次に、$n^2 + 3n$ が各奇数整数 $n$ に対して偶数であることを証明します。
:::

::: exercise exr:sum-of-two-evens {level=1 lean=true}
2 つの偶数の整数の合計が偶数であることを示します。まず証明を紙に書きます。次に、以下のLean証明を完了します。 @sec:proofs-in-lean の最初のリストをモデルとして使用します。

```lean
example : ∀ m n : ℤ, Even m → Even n → Even (m + n) := by
  intro m n hm hn
  sorry
```

Mathlib が `Even m` を「`m = r + r` を持つ `r` がある」と書くことを思い出してください。
:::

::: exercise exr:pf-write-contrapositive {level=1}
各ステートメントの対偶を書きます。次に、2 つの形式のうちどちらが証明しやすいかを言って、それを証明します。

1. $n^2$ が奇数の場合、$n$ も奇数になります。
2. $3n + 1$ が偶数の場合、$n$ は奇数になります。
3. $x$ を実数としましょう。 $x^2 + x < 0$の場合は$x < 0$。
:::

::: exercise exr:pf-find-counterexamples {level=1}
それぞれのステートメントに対する反例を挙げてください。

1. 各自然数 $n$ について、数値 $2^n + 1$ は素数です。
2. すべての整数 $a$ および $b$ について、$a$ が $b^2$ を除算する場合、$a$ は $b$ を除算します。
3. 各実数 $x > 0$、$\frac1x \le x$。
4. 2 より大きい各偶数は、2 つの異なる素数の合計です。
:::

::: exercise exr:pf-lean-change-line {level=1 lean=true}
これは @sec:proofs-in-lean の最初のリストです。

```lean
example : ∀ m n : ℤ, Odd m → Odd n → Even (m + n) := by
  intro m n hm hn
  rcases hm with ⟨k, hk⟩
  rcases hn with ⟨l, hl⟩
  exact ⟨k + l + 1, by omega⟩
```

証明が次のように示されるように、ステートメントと他の 1 行を変更します。

1. 2 つの奇数整数の差 $m - n$ は偶数です。
2. $m$ と $n$ が奇数の場合、数値 $m + n + 4$ は偶数になります。
:::

::: exercise exr:pf-sqrt-three {level=2}
$x^2 = 3$ で有理数 $x$ が存在しないことを証明します。まず、$n^2$ が 3 の倍数である場合、$n$ は 3 の倍数であることを証明します。対偶の場合と $n = 3k + 1$ および $n = 3k + 2$ の場合を使用します。
:::

::: exercise exr:pf-sqrt-six {level=2}
$x^2 = 6$ で有理数 $x$ が存在しないことを証明します。
:::

::: exercise exr:pf-two-and-three {level=2}
$2^a = 3^b$ を使用して、正の整数 $a$ および $b$ が存在しないことを証明します。
:::

::: exercise exr:pf-squares-mod-three {level=2}
整数 $j$ の場合、各整数の 2 乗が $3j$ または $3j + 1$ の形式になることを証明します。 $3j + 2$ という形式の整数は平方ではないことを推測します。
:::

::: exercise exr:pf-fourth-powers {level=2}
整数 $n$ の 4 乗 $n^4$ が 0、1、5、または 6 の数字で終わることを証明します。@ex:pf-last-digit のように消尽証明を使用します。
:::

::: exercise exr:pf-find-the-error {level=2}
それぞれの「証明」には間違いがあります。それを見つけて、その主張が真実かどうかを述べてください。

1. 主張: 2 つの奇数の整数の積は 2 乗です。証明: $m = 2k + 1$ と $n = 2k + 1$ とします。次に、$mn = (2k + 1)^2$、これは正方形です。
2. 主張: $n^2$ が 4 の倍数の場合、$n$ は 4 の倍数です。 証明: $n = 4k$ の場合、$n^2 = 16k^2 = 4(4k^2)$。
3. クレーム: 各整数 $n$、$n^2 \ge n$。証明: $n = 0, 1, 2, 3$ の場合、$0 \ge 0$、$1 \ge 1$、$4 \ge 2$、$9 \ge 3$ が得られます。
:::

::: exercise exr:pf-lean-parity {level=2 lean=true}
各Lean証明を完了します。仮説を分解するには `rcases` を使用し、証人を使用して `exact` を使用し、方程式には `omega` または `ring` を使用します。

```lean
example (n : ℤ) (h : Odd n) : Odd (n + 2) := by
  sorry

example (n : ℤ) (h : Even n) : Even (n * n) := by
  sorry

example (n : ℤ) : Odd (2 * n + 7) := by
  sorry
```
:::

::: exercise exr:pf-sqrt2-plus-sqrt3 {level=3}
$\sqrt2 + \sqrt3$ が非合理的であることを証明します。 @thm:no-rational-square-two および @exr:pf-sqrt-six を使用できます。
:::

::: exercise exr:pf-four-consecutive {level=3}
4 つの連続する整数に 1 を加えた積が 2 乗であることを証明します。$n(n + 1)(n + 2)(n + 3) + 1$ は、各整数 $n$ の 2 乗です。まず $n = 1, 2, 3$ の正方形を見つけます。
:::

::: exercise exr:pf-sum-of-two-squares {level=3}
$4j + 3$ という形式の整数は、整数の 2 乗の合計にはならないことを証明します。
:::

::: exercise exr:pf-primes-six {level=3}
3 より大きい各素数は、整数 $k$ に対して $6k + 1$ または $6k + 5$ の形式であることを証明します。逆は本当ですか？
:::

::: exercise exr:pf-irrational-power {level=4 source=jarden1953}
$a^b$ が有理となる無理数 $a$ と $b$ が存在することを証明します。 $\sqrt2^{\sqrt2}$という数字を考えてみましょう。それは合理的であるか非合理的である。それぞれのケースで、$a$ と $b$ を見つけます。

次に、証明によって 2 つの場合のどちらが成り立つのかが分からない理由を説明してください。この種の証明は、オブジェクトがそれを与えなくても存在することを示します。
:::

## それについて話してください

- なぜ 100 万回の小切手では 2 つの奇数の合計が偶数であることが証明されないのに、冒頭の点が偶数であることを証明できるのかを友人に説明してください。
- 学校の教科書の中から、直接的にも対比的にも証明できる記述を見つけてください。どの証明が好みですか、またその理由は何ですか?
- 数学者の中には、オブジェクトが与えられた場合にのみ存在証明を受け入れる人もいます。この観点から @exr:pf-irrational-power について議論します。
- コンピュータを使った消耗による証明には何百万ものケースが存在する可能性があります。そんな証拠を信じますか？何を確認したいですか?
- パートナーと話し合ってください。既知の証拠のない発言と虚偽の発言の違いは何ですか?
