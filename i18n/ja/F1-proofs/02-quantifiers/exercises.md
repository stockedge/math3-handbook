---
title: 演習
---

::: exercise exr:quant-truth-values {level=1}
各ステートメントの真理値を与えてください。 $\exists$ の真実の陳述については、証人を出してください。 $\forall$ の虚偽のステートメントについては、反例を示してください。

1. $\forall n \in \mathbb{N}, \; n^2 \ge 0$。
2. $\exists n \in \mathbb{N}, \; n + 5 = 2$。
3. $\exists x \in \mathbb{Z}, \; x + 5 = 2$。
4. $\forall x \in \mathbb{R}, \; x^2 + 1 > 0$。
5. $\forall n \in \mathbb{N}, \; n^2 + n$ は偶数です。
6. $\exists x \in \mathbb{Q}, \; x^2 = \tfrac94$。
7. $\forall x \in \mathbb{R}, \; |x| = x$。
:::

::: exercise exr:quant-truth-sets {level=1}
定義域は 1 から 12 までの整数です。各述語の真理値集合を与えます。

1. $x$ は 12 を割ります。
2. $x^2 > 50$。
3. $x$ は偶数で、$x$ は 12 を除算します。
4. $x$ は奇数、または $x > 9$ です。
5. $x^2 - 7x + 12 = 0$。
6. $x$ が偶数の場合は、$x > 6$。
:::

::: exercise exr:quant-symbols {level=1}
各文を記号で書きます。各文字のドメインが何であるかを言います。

1. すべての整数は偶数または奇数です。
2. ある実数はそれ自身の二乗に等しい。
3. 負の自然数はありません。
4. それぞれの正の実数は平方根を持ちます。
5. 最小の自然数があります。
6. すべての素数が奇数であるわけではありません。
:::

::: exercise exr:quant-negate-words {level=1}
各文を否定します。否定は平易な言葉で書き、最後まで「not」を入れます。

1. 部屋にいる生徒全員が電話を持っています。
2. 7時前に出発する電車もあります。
3. 各整数 $n$、$n^2 \ge n$。
4. $x^2 = -1$ という実数 $x$ があります。
5. 2 より大きいすべての偶数は 2 つの素数の合計です。
6. 毎日、国のどこかで雨が降ります。
:::

::: exercise exr:quant-lean-read {level=1 lean=true}
以下にLeanの 4 行を示します。

```lean
example : ∃ n : ℕ, n + n = 10 := ⟨5, rfl⟩
example : ∀ n : ℕ, 0 + n = n := fun n => Nat.zero_add n
example (h : ∀ x : ℤ, x * 0 = 0) : (7 : ℤ) * 0 = 0 := h 7
example : ∃ n : ℕ, n * n = 10 := ⟨3, rfl⟩
```

1. この本の各行の記述を記号に書きます。
2. $\exists$ の各行に証人の名前を入力します。 3 行目では、`h` という証明がどのオブジェクトに適用されるかを示します。
3. Leanは一行を拒否します。どれが、そしてなぜ他の目撃者がそれを修復できないのでしょうか?
:::

::: exercise exr:quant-nested-truth {level=2}
証人、証明者のルール、または疑い者の勝利の一手など、各発言の真実の値を理由とともに示します。

1. $\forall x \in \mathbb{N}, \; \exists y \in \mathbb{N}, \; y > x$。
2. $\exists x \in \mathbb{N}, \; \forall y \in \mathbb{N}, \; y \ge x$。
3. $\exists x \in \mathbb{Z}, \; \forall y \in \mathbb{Z}, \; y \ge x$。
4. $\forall x, y \in \mathbb{Q}, \; x < y \Rightarrow \exists z \in \mathbb{Q}, \; x < z < y$。
5. $\forall x \in \mathbb{Z}, \; \exists y \in \mathbb{Z}, \; x = 2y \vee x = 2y + 1$。
6. $\forall x \in \mathbb{Q}, \; x \ne 0 \Rightarrow \exists y \in \mathbb{Q}, \; xy = 1$。
7. $\forall x \in \mathbb{Z}, \; x \ne 0 \Rightarrow \exists y \in \mathbb{Z}, \; xy = 1$。
8. $\exists x \in \mathbb{R}, \; \forall y \in \mathbb{R}, \; xy = y$。
:::

::: exercise exr:quant-negate-nested {level=2}
各ステートメントを記号で否定し、「not」を最後に押し込みます。次に、その発言とその否定のどちらが正しいかを判断します。

1. $\forall x \in \mathbb{R}, \; \exists y \in \mathbb{R}, \; x + y = 1$。
2. $\exists M \in \mathbb{R}, \; \forall n \in \mathbb{N}, \; n \le M$。
3. $\forall \varepsilon > 0, \; \exists \delta > 0, \; \delta < \varepsilon$、$\mathbb{R}$を超えます。
4. $\forall x \in \mathbb{Z}, \; x \text{ even} \Rightarrow \exists y \in \mathbb{Z}, \; x = 4y$。
:::

::: exercise exr:quant-condition {level=2}
ドメインは$\mathbb{Z}$です。

1. 短縮形なしで $\forall x > 0, \; x^2 > x$ と書き、それが真かどうかを判断します。
2. 短縮形なしで $\exists x < 0, \; x^2 = 4$ と書き、それが真かどうかを判断します。
3. 整数 $x > 100$ には $x^2 < 0$ がないにもかかわらず、なぜ $\exists x, \; x > 100 \Rightarrow x^2 < 0$ が true になるのか説明してください。
4. 各整数 $x > 0$ には $x^2 > 0$ があるにもかかわらず、なぜ $\forall x, \; x > 0 \wedge x^2 > 0$ が false になるのか説明してください。
:::

::: exercise exr:quant-finite-domain {level=2}
ドメインは1、2、3の数字で、$P(x, y)$は「$x < y$」です。

1. 「and」と「or」を使用して $\forall x \, \exists y \, P(x, y)$ を記述し、量化子を付けずに 9 つのステートメント $P(a, b)$ を記述します。本当ですか？
2. $\exists y \, \forall x \, P(x, y)$ についても同じことを行います。
3. 述語「$x \le y$」についての質問 1 と 2 にもう一度答えてください。
:::

::: exercise exr:quant-unique-proofs {level=2}
それぞれのステートメントを証明または反証します。 For a proof, write the existence and the uniqueness apart.

1. $\exists! \, x \in \mathbb{R}, \; 3x - 7 = 2$。
2. $\exists! \, x \in \mathbb{R}, \; x^2 - 2x + 1 = 0$。
3. $\exists! \, x \in \mathbb{Z}, \; x^2 = x$。
4. $\exists! \, n \in \mathbb{N}, \; n + n = n$。
:::

::: exercise exr:quant-limit-game {level=2}
証明者として @sec:nested-quantifiers のリミット ゲームをプレイします。

1. For $a_n = \frac{1}{n + 1}$ and $\varepsilon = 0.01$, find an index $N$ such that $|a_n| < \varepsilon$ for each $n \ge N$.
2. $a_n = \frac{3}{n}$ および $\varepsilon = 0.01$ の場合は、そのような $N$ を見つけます。
3. For $a_n = \frac3n$, give a rule that finds $N$ from an arbitrary $\varepsilon > 0$, and prove that it wins.
4. 今度はダウターとしてプレイしてください。 Show that $b_n = 1 + \frac1n$ does not tend to 0: give an $\varepsilon > 0$ for which each index $N$ loses.
:::

::: exercise exr:quant-lean-push-neg {level=2 lean=true}
Replace each `sorry` by a proof, and try your answer in the web editor. After `push Not`, write the new goal down before you go on.

```lean
example : ¬ ∀ n : ℕ, n * n ≠ 16 := by
  push Not
  sorry

example : ¬ ∃ n : ℕ, n + 1 = 0 := by
  push Not
  sorry
```

Use a pair for a goal with `∃`, and the lines `intro n` and `omega` for a goal with `∀`.
:::

::: exercise exr:quant-distribute {level=3}
Let $P(x)$ and $Q(x)$ be predicates on a domain $D$.

1. Prove that $\forall x \, (P(x) \wedge Q(x))$ and $\forall x \, P(x) \wedge \forall x \, Q(x)$ have the same truth value.
2. Prove that $\exists x \, (P(x) \vee Q(x))$ and $\exists x \, P(x) \vee \exists x \, Q(x)$ have the same truth value.
3. Show that $\forall x \, (P(x) \vee Q(x))$ and $\forall x \, P(x) \vee \forall x \, Q(x)$ can have different truth values. 2 つのうちのどちらがもう一方を暗示していますか?
4. $\exists x \, (P(x) \wedge Q(x))$ と $\exists x \, P(x) \wedge \exists x \, Q(x)$ についても同じことを行います。
:::

::: exercise exr:quant-unique-forms {level=3}
$P(x)$ を述語とします。 @def:unique-existence のステートメントが次のことを証明します。
$$ \exists x \, \bigl( P(x) \wedge \forall y \, (P(y) \Rightarrow y = x) \bigr) , $$
has the same truth value as the second form of @sec:unique-existence,
$$ \exists x \, P(x) \; \wedge \; \forall b \, \forall c \, \bigl( P(b) \wedge P(c) \Rightarrow b = c \bigr) . $$
:::

::: exercise exr:quant-bounded {level=3}
A function $f$ from $\mathbb{R}$ to $\mathbb{R}$ is bounded when $\exists M \in \mathbb{R}, \; \forall x \in \mathbb{R}, \; |f(x)| \le M$.

1. 各関数 $f$ に対して $\forall x \in \mathbb{R}, \; \exists M \in \mathbb{R}, \; |f(x)| \le M$ が true であることを示します。これで各関数が制限されないのはなぜですか?
2. 「$f$は有界である」の否定を記号と言葉で書きましょう。
3. $f(x) = x^2$ が有界ではないことを証明します。
4. $f(x) = \frac{1}{1 + x^2}$ が有界であることを証明します。
:::

::: exercise exr:quant-unique-numbers {level=3}
Prove each statement of unique existence about the real numbers.

1. There is exactly one real number $e$ with $e \cdot x = x$ for each real number $x$.
2. For each real number $a$ there is exactly one real number $b$ with $a + b = 0$.
3. 各 $a \ne 0$、すべての $b$ および $c$ には、$ax + b = c$ を持つ実数 $x$ が 1 つだけ存在します。
4. 2.の記述を記号で書きます。 $\forall a$ と $\exists! \, b$ が入れ替わってもそれは当てはまりますか?
:::

::: exercise exr:quant-prenex {level=4 source=enderton2001}
A formula is in prenex form when all its quantifiers stand at the front, as in $\forall x \, \exists y \, (P(x) \Rightarrow Q(y))$. $P(x)$ を少なくとも 1 つのオブジェクトを持つドメイン $D$ 上の述語とし、$S$ を文字 $x$ が出現しないステートメントとします。

1. Prove that $\forall x \, P(x) \wedge S$ and $\forall x \, (P(x) \wedge S)$ have the same truth value, and that the same holds with $\exists$ and with $\vee$.
2. Prove that $(\forall x \, P(x)) \Rightarrow S$ and $\exists x \, (P(x) \Rightarrow S)$ have the same truth value. $D$ が空でないことはどこで必要ですか?
3. $\forall x \, P(x) \Rightarrow \exists y \, Q(y)$ の prenex 形式を検索します。
4. $\neg$、$\wedge$、$\vee$、$\Rightarrow$ および量化子を使用した述語から構築された各式に、prenex 形式の同等の式がある理由を説明してください。

prenex 形式は、数理論理学 [@enderton2001, Chapter 2] の標準ステップです。
:::

## それについて話してください

- 友人にオープニングのマネージャーと清掃員の違いを説明してください。 「それぞれ」と「いくつか」の順序だけが異なる、別の日常文のペアを見つけます。
- 「数字は偶数である」または「三角形は二等辺である」など、学校の教科書から 3 つの定義を収集します。どの量化子が隠されているのでしょうか?
- $a_n = \frac1n$ および $b_n = (-1)^n$ のパートナーとリミット ゲームをプレイします。各試合の勝者は誰ですか?勝者はどのように決まるのでしょうか?
- 「光るものは金だけではない。」ことわざの意味とその言葉が何を言っているかを話し合い、両方を記号で書きます。
- 空のドメインに対する「すべての $x$ に対して」が真実である理由をパートナーと話し合ってください。これは、第 1 章の誤った仮説との暗示に関する空虚な真実と一致しますか?
