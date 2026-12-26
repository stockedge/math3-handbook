---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:quant-predicates
1. $\mathbb{N}$ の場合: 0、1、2、3。 $\mathbb{Z}$ の場合: $-3, -2, -1, 0, 1, 2, 3$。
2. $P(x) \wedge Q(x)$: 6、8、10。含意 $P(x) \Rightarrow Q(x)$ は、$x$ が偶数で $x \le 4$ の場合、つまり 2 と 4 の場合にのみ false になります。したがって、その真理値集合は 1、3、5、6、7、8、9、10 になります。
3. はい。これは実数のペアごとにステートメントを与え、そのようなステートメントはそれぞれ true です。したがって、真理集合はすべてのペアで構成されます。
:::

::: answer chk:quant-for-all-exists
1. (a) True: 各 $n$ の $n + 1 > n$。 (b) 偽: $1^2 = 1$ および $2^2 = 4$、および他の整数の 2 乗は 0 または少なくとも 4 です。 (c) 偽: $x = \tfrac12$ の場合、$x^3 = \tfrac18 < \tfrac12$ が得られます。 (d) 確かに、証人 $x = \tfrac23$ がいる。
2. $P(1) \vee P(2) \vee P(3) \vee P(4)$。$P(x)$ は「$x^2 = x + 2$」です。ステートメントは、$1 = 3$、$4 = 4$、$9 = 5$、および $16 = 6$ です。 2 番目が true なので、証人 2 の「または」が true になります。
3. $\forall n \in \mathbb{Z}, \; n \text{ odd} \Rightarrow n^2 \text{ odd}$。
4. 文字 $y$ はバインドされていますが、$x$ はバインドされていません。この文には、実際の $y$ ごとに $x + y > y$、つまり $x > 0$ と書かれています。したがって、これは実数 $x > 0$ に正確に当てはまります。
:::

::: answer chk:quant-negation
1. (a) $\exists x \in \mathbb{R}, \; x^2 \le 0$。 (b) $\forall n \in \mathbb{N}, \; n^2 \ne 2n$。 (c) $\exists x > 0, \; \forall y > 0, \; y \ge x$。
2. (a) 証人 $x = 0$ がいる場合、否定は真です。 (b) 証言は真実であり、証人は $n = 2$ (または $n = 0$) です。 (c) このステートメントは真です。$x > 0$ に対して証明者は $y = \tfrac{x}{2}$ と答えます。
3. 「クラスの生徒の中にトルストイの本を一冊も読んだことがない人がいます。」
:::

::: answer chk:quant-nested
1. (a) 真実です。証人 $x = 0$ がいます。 (b) 偽: $y = 0$ の場合、自然数 $x < 0$ は存在しません。 (c) True: 証明者は $y = x^2$ と答えます。 (d) 誤り: 1 つの $y$ を $0^2$ および $1^2$ と等しくすることはできません。
2. $\tfrac1n < 0.003$、つまり $n > 333.3\ldots$ が必要なので、$N = 334$ が勝ちます。
3. $\exists x \in \mathbb{R}, \; \forall y \in \mathbb{R}, \; y^2 \ne x$。否定は真です。実数の二乗は負ではないため、$x = -1$ は証人です。
:::

::: answer chk:quant-unique
1. 存在：$5 \cdot 3 - 2 = 13$。一意性: $5b - 2 = 13$ と $5c - 2 = 13$ の場合、$5b = 5c$、つまり $b = c$。
2. 1 つ目は true です。$x^2 < 1$ の整数は 0 だけです。 2 番目は false です。$-1$、0 と 1 はすべて $x^2 < 2$ になります。
3. $n$ に $P(n)$ がある自然数が存在しないか、両方とも $P$ を持つ 2 つの異なる自然数が存在します。
:::

::: answer chk:quant-lean
1. $\forall x \in \mathbb{Z}, \; \exists y \in \mathbb{Z}, \; y > x$。それは本当です。証明者は $y = x + 1$ と答えます。
2. 証人は4です。
3. `∀ n, ∃ m, n < m`。
:::

## 演習

::: solution exr:quant-truth-values
1. True: 平方は決して負になりません。
2. False: 各自然数 $n$ に対する $n + 5 \ge 5 > 2$。
3. 確かに、証人$x = -3$がいます。
4. True: $x^2 \ge 0$、つまり $x^2 + 1 \ge 1 > 0$。
5. True: $n^2 + n = n(n + 1)$、および 2 つの連続する数値のうちの 1 つが偶数です。
6. 確かに、証人$x = \tfrac32$がいます。
7. 偽、反例 $x = -1$: $|-1| = 1 \ne -1$。
:::

::: solution exr:quant-truth-sets
1. 1, 2, 3, 4, 6, 12.
2. $7^2 = 49$ および $8^2 = 64$ 以降、8、9、10、11、12。
3. 2, 4, 6, 12.
4. 1, 3, 5, 7, 9, 10, 11, 12.
5. $x^2 - 7x + 12 = (x - 3)(x - 4)$以降は3、4。
6. この含意は、偶数 $x \le 6$、つまり 2、4、6 についてのみ false になります。したがって、真理値集合は 1、3、5、7、8、9、10、11、12 となります。
:::

::: solution exr:quant-symbols
1. $\forall n \in \mathbb{Z}, \; n \text{ even} \vee n \text{ odd}$。
2. $\exists x \in \mathbb{R}, \; x^2 = x$。
3. $\neg \exists n \in \mathbb{N}, \; n < 0$、または同じ意味で $\forall n \in \mathbb{N}, \; n \ge 0$。
4. $\forall x \in \mathbb{R}, \; x > 0 \Rightarrow \exists y \in \mathbb{R}, \; y^2 = x$。
5. $\exists m \in \mathbb{N}, \; \forall n \in \mathbb{N}, \; m \le n$。
6. $\neg \forall p \in \mathbb{N}, \; p \text{ prime} \Rightarrow p \text{ odd}$。
:::

::: solution exr:quant-negate-words
1. 部屋にいる生徒の中には電話を持っていない人もいます。
2. 各列車は7時以降に出発します。
3. $n^2 < n$ を持つ整数 $n$ があります。 (この否定は false です。つまり、ステートメントは true です。)
4. 各実数 $x$、$x^2 \ne -1$。
5. 2 より大きい偶数の中には、2 つの素数の合計ではありません。
6. 全国どこでも雨が降らない日があります。
:::

::: solution exr:quant-lean-read
1. 4 つのステートメントは $\exists n \in \mathbb{N}, \; n + n = 10$ です。 $\forall n \in \mathbb{N}, \; 0 + n = n$;仮説 $\forall x \in \mathbb{Z}, \; x \cdot 0 = 0$ の下での、$\mathbb{Z}$ 内のステートメント $7 \cdot 0 = 0$。そして$\exists n \in \mathbb{N}, \; n \cdot n = 10$。
2. 最初の行の証人は 5 です。 3 行目では、`h` が整数 7 に適用されます。 最後の行の証人は 3 です。
3. Lean は、$3 \cdot 3 = 9 \ne 10$ のため最後の行を拒否します。他の証人は機能しません: $3^2 = 9 < 10 < 16 = 4^2$。したがって、平方 10 を持つ自然数はなく、ステートメントは偽です。
:::

::: solution exr:quant-nested-truth
1. そうです。証明者は $y = x + 1$ と答えます。
2. 確かに、証人 $x = 0$ の場合、各自然数は少なくとも 0 です。
3. 誤りです。各 $x$ に対して、疑い者は $y = x - 1$ と答えますが、$x - 1 \ge x$ は false です。
4. そうです。 $x < y$ の場合、証明者は $z = \frac{x + y}{2}$ と答えます。これは合理的で、$x$ と $y$ の間にあります。
5. そうです。 $x$ が偶数の場合、整数 $y$ の場合は $x = 2y$。 $x$ が奇数の場合、$x - 1$ は偶数であるため、整数 $y$ の場合は $x = 2y + 1$ になります。
6. そうです。 $x \ne 0$ の場合、証明者は $y = \frac1x$ と答えますが、これは合理的です。
7. 誤りです。疑う人は $x = 2$ を選択します。すると、$xy = 2y$ は各整数 $y$ に対して偶数なので、$xy \ne 1$ になります。
8. 確かに、証人 $x = 1$ は、$y$ ごとに $1 \cdot y = y$ になります。
:::

::: solution exr:quant-negate-nested
1. $\exists x \in \mathbb{R}, \; \forall y \in \mathbb{R}, \; x + y \ne 1$。このステートメントは真実です。証明者は $y = 1 - x$ と答えます。
2. $\forall M \in \mathbb{R}, \; \exists n \in \mathbb{N}, \; n > M$。否定は真です。各 $M$ には、$M$ より大きい自然数が存在します。したがって、自然数には上限がありません。
3. $\exists \varepsilon > 0, \; \forall \delta > 0, \; \delta \ge \varepsilon$。このステートメントは真実です。証明者は $\delta = \frac{\varepsilon}{2}$ と答えます。
4. $\exists x \in \mathbb{Z}, \; x \text{ even} \wedge \forall y \in \mathbb{Z}, \; x \ne 4y$。証人 $x = 2$ の場合、否定は真です。これは偶数であり、$4y = 2$ には整数解がありません。
:::

::: solution exr:quant-condition
1. $\forall x, \; x > 0 \Rightarrow x^2 > x$。偽、反例 $x = 1$: $1 > 0$ ですが、$1^2 = 1$ は 1 より大きくありません。
2. $\exists x, \; x < 0 \wedge x^2 = 4$。確かに、証人$x = -2$がいます。
3. $x = 0$ を取得してください。仮説 $0 > 100$ は偽であるため、含意は真であり、0 が証人です。このステートメントでは、「一部の $x > 100$ には $x^2 < 0$ がある」という間違った接続詞 ($\exists x, \; x > 100 \wedge x^2 < 0$) が使用されており、これは false です。
4. $x = 0$ の場合、$x > 0$ の部分は false であるため、「and」は false であり、0 は反例です。このステートメントでは、各整数は正であると述べています。意図したステートメントは $\forall x, \; x > 0 \Rightarrow x^2 > 0$ であり、これは true です。
:::

::: solution exr:quant-finite-domain
1. $\bigl(P(1,1) \vee P(1,2) \vee P(1,3)\bigr) \wedge \bigl(P(2,1) \vee P(2,2) \vee P(2,3)\bigr) \wedge \bigl(P(3,1) \vee P(3,2) \vee P(3,3)\bigr)$。ドメイン内に 3 より大きい $y$ がないため、3 番目の部分は false です。したがって、ステートメントは false です。
2. $\bigl(P(1,1) \wedge P(2,1) \wedge P(3,1)\bigr) \vee \bigl(P(1,2) \wedge P(2,2) \wedge P(3,2)\bigr) \vee \bigl(P(1,3) \wedge P(2,3) \wedge P(3,3)\bigr)$。各部分に $P(1,1)$、$P(2,2)$、$P(3,3)$ という虚偽のステートメントがあるため、ステートメントは false です。
3. 「$x \le y$」の場合、両方のステートメントが true です。質問 2 では、$1 \le 3$、$2 \le 3$、$3 \le 3$ であるため、最後の部分は true です。 @prop:exists-forall-implies-forall-exists により、質問 1 のステートメントも真となり、ここでは $y = 3$ が各 $x$ にサービスを提供します。
:::

::: solution exr:quant-unique-proofs
1. そうです。存在：$3 \cdot 3 - 7 = 2$。一意性: $3b - 7 = 2$ と $3c - 7 = 2$ の場合、$3b = 3c$、つまり $b = c$。
2. そうです。存在：$1 - 2 + 1 = 0$。一意性: $x^2 - 2x + 1 = (x - 1)^2$、正方形は数値が 0 の場合のみ 0 になります。したがって、各解は $x - 1 = 0$、つまり $x = 1$ になります。
3. False: 0 と 1 は 2 つの異なる解です。
4. そうです。存在：$0 + 0 = 0$。一意性: $n + n = n$ は、両側から $n$ を引くと $n = 0$ になります。したがって、それぞれの解は 0 になります。
:::

::: solution exr:quant-limit-game
1. $\frac{1}{n + 1} < 0.01$、つまり $n + 1 > 100$ が必要です。したがって、$N = 100$が勝ちます。
2. $\frac3n < 0.01$、つまり $n > 300$ が必要です。したがって、$N = 301$が勝ちます。
3. ルール: 自然数 $N > \frac{3}{\varepsilon}$ を選択します。次に、$n \ge N$ ごとに $n > \frac3\varepsilon$、つまり $\frac3n < \varepsilon$、$|a_n - 0| < \varepsilon$ が得られます。
4. 疑う人は $\varepsilon = 1$ を選択します。各インデックス $N$ に対して、疑い者は $n = N$ (または $N = 0$ の場合は $n = 1$) と回答します。次に $|b_n| = 1 + \frac1n > 1$ なので、$|b_n| < 1$ は失敗します。したがって、「$b_n$ は 0 になる傾向がある」という記述は誤りです。
:::

::: solution exr:quant-lean-push-neg
`push Not` の後の最初の目標は `∃ n, n * n = 16` です。証拠は `⟨4, rfl⟩` のペアです。 2 番目のゴールは `∀ n, n + 1 ≠ 0` で、`intro n` と `omega` のラインがそれを証明しています。

```lean
example : ¬ ∀ n : ℕ, n * n ≠ 16 := by
  push Not
  exact ⟨4, rfl⟩

example : ¬ ∃ n : ℕ, n + 1 = 0 := by
  push Not
  intro n
  omega
```
:::

::: hint exr:quant-distribute
パート 1 と 2 では、それぞれの側が他方が偽の場合に正確に偽であることを示します。パート 3 では、整数、$P(x)$ ($x$ は偶数) と $Q(x)$ ($x$ は奇数) を取得します。パート 4 では、同じ述語を使用します。各ペアにおいて、$\forall P \vee \forall Q$ または $\exists (P \wedge Q)$ に関する記述は、もう一方のペアを暗示します。
:::

::: hint exr:quant-unique-forms
最初の形式から 2 番目の形式へ: 証人 $x$ が存在し、プロパティを持つ 2 つのオブジェクト $b$ および $c$ は両方とも $x$ に等しい。 2 番目から最初へ: 最初の部分の証人 $x$ を取得し、2 番目の部分を $b = y$ と $c = x$ に適用します。
:::

::: hint exr:quant-bounded
1. 各 $x$ に対して、証明者は $x$ に応じて $M = |f(x)|$ を選択できます。 「$f$ が制限されている」では、1 つの $M$ がすべての $x$ に対応する必要があります。マネージャーと清掃員を比較してください。
2. $\forall M, \; \exists x, \; |f(x)| > M$: すべての値を制限する数値はありません。
3. 特定の $M$ については、$x = |M| + 1$ を試してください。
4. $1 + x^2 \ge 1$。
:::

::: hint exr:quant-unique-numbers
1. 存在：$e = 1$。一意性: $e$ と $e'$ が両方とも機能する場合は、$x = 1$ を $e$ のプロパティに入れ、$e \cdot 1$ を $e'$ のプロパティと比較します。または、一方に $x = e'$ を入れ、もう一方に $x = e$ を入れます。
2. 存在：$b = -a$。一意性: $a + b = 0$ と $a + b' = 0$ の場合は減算します。
3. 存在：$x = \frac{c - b}{a}$。一意性: @ex:quant-unique-linear など。
4. $\forall a \in \mathbb{R}, \; \exists! \, b \in \mathbb{R}, \; a + b = 0$。順序が変更されると、1 つの $b$ が各 $a$ にサービスを提供する必要があります。
:::

::: hint exr:quant-prenex
1. $S$ が true の場合、双方とも $\forall x \, P(x)$ となります。 $S$ が false の場合、左側は false になります。 $D$ にはオブジェクト $a$ があり、$P(a) \wedge S$ は false であるため、右側も false になります。空ではないドメインは、$\forall$ と $\wedge$ および $\exists$ と $\vee$ にとって重要です。
2. $A \Rightarrow S \equiv \neg A \vee S$ とスワップ ルールを使用します。空のドメインでは、左側は $S$ で、右側は false です。
3. $\exists x \, \exists y \, (P(x) \Rightarrow Q(y))$、空ではないドメイン。
4. 式を段階的に構築していきます。各ステップで、2 つの量化子が同じ文字を共有しないようにバインドされた文字の名前を変更し、パート 1 と 2 のルールおよび交換ルールに従って量化子を移動します。
:::
