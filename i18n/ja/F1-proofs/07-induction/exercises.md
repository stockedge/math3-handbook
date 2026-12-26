---
title: 演習
---

::: exercise exr:ind-closed-sums {level=1}
$n \geq 1$ ごとに、帰納法によって各式を証明します。まず$n = 1, 2, 3$を確認してください。

1. $1^2 + 2^2 + \dots + n^2 = \dfrac{n(n + 1)(2n + 1)}{6}$。
2. $1^3 + 2^3 + \dots + n^3 = \left( \dfrac{n(n + 1)}{2} \right)^2$。
3. $1 \cdot 2 + 2 \cdot 3 + \dots + n(n + 1) = \dfrac{n(n + 1)(n + 2)}{3}$。
:::

::: exercise exr:ind-telescoping {level=1}
$n = 1, 2, 3, 4$ の $\sum_{i=1}^{n} \frac{1}{i(i + 1)}$ を計算します。公式を推測し、帰納法で証明します。
:::

::: exercise exr:ind-divisibility {level=1}
各 $n \in \mathbb{N}$ について、帰納法によって次のことを証明します。

1. 5 は $6^n - 1$ を除算します。
2. 9 は $10^n - 1$ を除算します。
3. $n^3 - n$を6で割ります。 (手順では、$(k + 1)^3 - (k + 1)$ を展開し、$k(k + 1)$ が偶数であることを使用します。)
:::

::: exercise exr:ind-compute-notation {level=1}
1. $\sum_{i=1}^{5} (2i - 1)$、$\sum_{i=0}^{4} 2^i$、および $\prod_{i=1}^{5} 2$ を計算します。
2. $n = 2, 3, 4, 5$ の $\prod_{i=2}^{n} \left( 1 - \frac{1}{i} \right)$ を計算します。式を推測し、$n = 2$ から帰納法で証明します。
3. 階乗を計算せずに、$7!/5!$ と $10!/(8! \, 2!)$ を計算します。
:::

::: exercise exr:ind-pascal-rows {level=1}
1. パスカルの三角形の8行目、9行目、10行目をパスカルの法則で書き、階乗式で$\binom{10}{4}$を調べます。
2. $(2x - 1)^5$ を @thm:binomial-theorem で展開します。
3. $(1 + x)^{12}$ で $x^3$ の前の番号を見つけます。
:::

::: exercise exr:ind-two-pow-square {level=2}
1. $2^n > n^2$ はどの $n \in \{0, 1, \dots, 6\}$ ですか?
2. 各 $n \geq 5$ について $2^n > n^2$ であることを証明します。このステップでは、$2k^2 > (k + 1)^2$、つまり $k^2 > 2k + 1$ が必要です。まず $k \geq 5$ についてこれを証明してください。
:::

::: exercise exr:ind-bernoulli-more {level=2}
1. それぞれの実際の $x \geq 0$ とそれぞれの $n \in \mathbb{N}$ について $(1 + x)^n \geq 1 + nx + \frac{n(n - 1)}{2} x^2$ であることを証明します。
2. @prop:bernoulli-inequality を使用して、各 $n \geq 1$ の $\left(1 - \frac{1}{2n}\right)^n \geq \frac{1}{2}$ を証明します。
3. パート 1 を使用して、各 $n$ の $2^n > \frac{n^2}{4}$ を証明します。
:::

::: exercise exr:ind-power-laws {level=2}
再帰定義 $x^0 = 1$、$x^{k+1} = x^k \cdot x$、および実数の算術規則のみを使用してください。

1. $m$ を固定して $n$ の帰納法により、各 $m, n \in \mathbb{N}$ の $x^{m+n} = x^m x^n$ を証明します。
2. $n$ の帰納法で $(x^m)^n = x^{mn}$ を証明します。
3. $(xy)^n = x^n y^n$を証明してください。
:::

::: exercise exr:ind-sqrt-three {level=2}
@ex:ind-sqrt-two を適応させて、$\sqrt{3}$ が合理的ではないことを証明します。 $b \geq 1$ を $b\sqrt{3} = a \in \mathbb{N}$ で最小にし、$b' = a - b$ を使用します。 $0 < b' < b$ と $b'\sqrt{3} = 3b - a$ を表示します。証明には $1 < \sqrt{3} < 2$ が使用されていますか?
:::

::: exercise exr:ind-hockey-stick {level=2}
$n = k$ から $n$ への帰納法により、$0 \leq k \leq n$ に対する $\sum_{i=k}^{n} \binom{i}{k} = \binom{n + 1}{k + 1}$ を証明します。 @fig:pascal-triangle の $k = 2$ と $n = 6$ の合計のエントリにマークを付けて、「ホッケー スティック」という名前を説明します。
:::

::: exercise exr:ind-find-flaw {level=2}
すべての自然数が等しいというこの証明の間違いを見つけてください。 「$P(n)$にこう言わせてください。$\max(a, b) = n$を含むすべての$a, b \in \mathbb{N}$に対して、$a = b$があります。$\max(a, b) = 0$の場合は、$a = b = 0$です。$P(k)$と仮定して、$\max(a, b) = k + 1$とします。次に、$\max(a - 1, b - 1) = k$、つまり、$a - 1 = b - 1$×$P(k)$、そして$a = b$です。」
:::

::: exercise exr:ind-lean-even-sum {level=2 lean=true}
@sec:induction-in-lean の証明 `odd_sum` をコピーし、そのステートメントのみを変更して、Lean で $2 + 4 + \dots + 2n = n(n + 1)$ を証明します。

```lean
theorem even_sum (n : ℕ) :
    ∑ i ∈ Finset.range n, (2 * i + 2) = n * (n + 1) := by
  sorry
```

`ring` は誘導ステップでどのような目標を達成しますか?
:::

::: exercise exr:ind-fib-calls-compute {level=2 compute=true}
@sec:recursive-definitions の Go 関数 `FibRec` および `FibIter` を使用します。

1. $n = 0, 1, \dots, 30$ については、$F_n$ と `FibRec` の呼び出し数を出力し、@prop:ind-fib-calls を確認します。
2. `FibRec(35)` と `FibIter(35)` の時間を測定します。 @prop:fibonacci-bound と比率 $F_{n+1} / F_n \approx 1.618$ を使用して、`FibRec(n)` の時間が $n$ とともにどのように増加するかを予測します。
3. @sec:recursive-definitions のディスク パズルの手をリストする再帰 Go 関数を作成し、$n \leq 20$ に対して $2^n - 1$ の手を行うことを確認します。
:::

::: exercise exr:ind-tromino-count {level=3}
1. @prop:ind-tromino の証明に従って、行 3、列 6 の正方形を削除した 8 × 8 ボードをタイル状に並べます。タイリングを描きます。
2. $t_n$ を、$2^n$ by $2^n$ ボードのタイリング内のトロミノの数とします。 $t_n$ の再帰を書き、帰納法によって $t_n = (4^n - 1)/3$ を証明します。
3. 6×6のボードから1マスを取り除いたマスは35個あります。なぜ証明が機能しないのか、そしてなぜトロミノによるタイル化が存在しないのかを説明してください。
:::

::: exercise exr:ind-stamps-three-five {level=3}
1. 3 セントと 5 セントの切手で支払えるのは、1 ～ 15 セントのうちどれですか?
2. 強力な帰納法によって、$n \geq 8$ の各金額を支払うことができることを証明します。基本ケースはいくつ必要ですか?またその理由は何ですか?
3. 通常の帰納法で 2 番目の証明を行います。$k$ セントの切手を $k + 1$ セントの切手に変更する方法を示します。 5 セント切手がある場合と、3 セント切手が少なくとも 3 枚ある場合の 2 つのケースを使用します。
:::

::: exercise exr:ind-fibonacci-identities {level=3}
フィボナッチ数を証明します。

1. $n \in \mathbb{N}$ごとに$F_1 + F_2 + \dots + F_n = F_{n+2} - 1$。
2. 各 $n \geq 1$ の $F_{n+1} F_{n-1} - F_n^2 = (-1)^n$ (カッシーニの ID)。
3. $n$ の誘導による、$m \geq 1$ および $n \in \mathbb{N}$ のそれぞれに対する $F_{m+n} = F_m F_{n+1} + F_{m-1} F_n$。
4. $n \geq 1$ごとに$F_{2n} = F_n (F_{n+1} + F_{n-1})$。次に、$F_n$ が $F_{2n}$ を割ることを推測します。
:::

::: exercise exr:ind-binet {level=3}
$\varphi = \frac{1 + \sqrt{5}}{2}$ と $\psi = \frac{1 - \sqrt{5}}{2}$ とします。

1. $\varphi^2 = \varphi + 1$ と $\psi^2 = \psi + 1$ を表示します。
2. 強力な帰納法によって、各 $n \in \mathbb{N}$ が $F_n = \dfrac{\varphi^n - \psi^n}{\sqrt{5}}$ であることを証明します。
3. 各 $n \geq 1$ について $F_n \geq \varphi^{n-2}$ であることを証明します。
:::

::: exercise exr:ind-binary-unique {level=3}
@ex:ind-powers-of-two は、各 $n \geq 1$ が 2 の個別の累乗の合計であることを示します。合計が一意であることを証明します。$2^{a_1} + \dots + 2^{a_r} = 2^{b_1} + \dots + 2^{b_s}$ と $a_1 > \dots > a_r$ および $b_1 > \dots > b_s$ の場合、各 $i$ の $r = s$ と $a_i = b_i$ になります。合計の値に強い帰納法を使用して、まず $2^0 + 2^1 + \dots + 2^{m-1} < 2^m$ を証明します。
:::

::: exercise exr:ind-lean-geometric {level=3 lean=true}
@sec:induction-in-lean は `Finset.sum_range_succ` との和を証明します。除算なしで $r = 3$ の @prop:finite-geometric-sum の場合をLeanで証明します。

```lean
theorem geom_three (n : ℕ) :
    2 * (∑ i ∈ Finset.range n, 3 ^ i) + 1 = 3 ^ n := by
  sorry
```

帰納ステップでは、`Finset.sum_range_succ` と `pow_succ` で書き直し、次に右から左へ帰納仮説 `← ih` で書き直します。 `ring` がゴールを閉じる前に、この最後の書き換えがゴールに対して何をするのか説明してください。
:::

::: exercise exr:ind-am-gm {level=4 source=cauchy1821}
算術平均と幾何平均の不等式は次のようになります: 正の実数 $x_1, \dots, x_n$ の場合、
$$ \sqrt[n]{x_1 x_2 \cdots x_n} \leq \frac{x_1 + x_2 + \dots + x_n}{n} . $$
コーシーは 1821 年に、前方と後方に進む帰納法を使ってそれを証明しました。

1. $(\sqrt{x_1} - \sqrt{x_2})^2 \geq 0$ から $n = 2$ のケースを証明します。
2. 前へ: $n$ の場合が $2n$ の場合を与えることを証明します。 $n$ のケースを $x_1, \dots, x_n$ および $x_{n+1}, \dots, x_{2n}$ に適用し、次にケース 2 を 2 つの手段に適用します。各 $m$ のケース $n = 2^m$ を推定します。
3. 逆方向: $n$ の場合が $n \geq 3$ に対して $n - 1$ の場合を与えることを証明します。 $n$ のケースを $x_1, \dots, x_{n-1}$ と $x_n = A$ に適用します。ここで、$A$ は $x_1, \dots, x_{n-1}$ の平均です。
4. パート 2 と 3 が一緒になって各 $n \geq 1$ の不等式を証明する理由を説明してください。
:::

## それについて話してください

- @fig:dominoes のドミノは帰納法の絵です。絵のどこが失敗しているのでしょうか？無限の行と、「すべてが落ちる」が何を意味するかを考えてください。
- 通常の帰納法、強力な帰納法、および適切な順序付けは、同じことを証明します。どちらが最も自然だと思いますか?また、ある形式の方が別の形式よりも校正が読みやすいのはなぜですか?
- コンピューターは、$n$ の最初の 100 万個の値の式をチェックできます。なぜそれが証拠にならないのですか？ @sec:natural-numbers の多項式 $n^2 + n + 41$ を思い出してください。
- $F_n$ の再帰関数は正しいですが、遅いです。正しいプログラムで十分ですか?プログラムに関する証拠には他に何を記載すべきでしょうか?
