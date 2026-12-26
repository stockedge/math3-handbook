---
title: ペルシーケンス
---

多項式から累乗への道は、1 つの方程式ファミリー $x^2 - (a^2 - 1) y^2 = 1$ を通過します。その解は累乗のように増加し、その剰余は方程式として記述できるほど明確な規則に従います。

## シーケンス

$a \ge 2$ を修正し、$d = a^2 - 1$ にします。 $(a - 1)^2 < d < a^2$、$d$は正方形ではないので、$\sqrt{d}$は無理数であり、整数$r, s$を持つ$r + s \sqrt{d}$は$r$と$s$を決定します。

::: definition def:mrdp-pell-sequence (ペルシーケンス)
$a \ge 2$ および $n \ge 0$ の場合、自然数 $x_n(a)$ および $y_n(a)$ は次のように定義されます。
$$ x_n(a) + y_n(a) \sqrt{d} = (a + \sqrt{d})^n , \qquad d = a^2 - 1 . $$
:::

::: lean def:mrdp-pell-sequence
:::

これらは、$a$ の **ペル シーケンス**です。 $a$が固定の場合は$x_n$、$y_n$と書きます。つまり、$x_0 = 1$、$y_0 = 0$、$x_1 = a$、$y_1 = 1$です。 $a = 2$ の場合、ペアは $(1, 0)$、$(2, 1)$、$(7, 4)$、$(26, 15)$、$(97, 56)$ です。

マップ $r + s \sqrt{d} \mapsto r - s \sqrt{d}$ は和と積を尊重するため、$x_n - y_n \sqrt{d} = (a - \sqrt{d})^n$ になります。 2 つを乗算すると、$x_n^2 - d y_n^2 = (a^2 - d)^n = 1$ になります。 $(a + \sqrt{d})^{-1} = a - \sqrt{d}$ なので、$(a + \sqrt{d})^{m \pm n}$ と累乗の積を比較すると、加算式が得られます。
$$ x_{m \pm n} = x_m x_n \pm d \, y_m y_n , \qquad y_{m \pm n} = x_n y_m \pm x_m y_n , $$
マイナス記号は $n \le m$ です。 $m + 1$ と $m - 1$ の式を追加すると、反復が得られます。
$$ x_{m + 1} = 2a \, x_m - x_{m - 1} , \qquad y_{m + 1} = 2a \, y_m - y_{m - 1} . $$
加算式$y_{m + 1} = x_m + a y_m > y_m$より、$y_n$が増加し、$y_n \ge n$となり、同様に$x_n$が増加します。再発により $(2a - 1) y_m \le y_{m + 1} \le 2a \, y_m$ が得られるため、$(2a - 1)^n \le y_{n + 1} \le (2a)^n$ (@fig:mrdp-growth) になります。 $x_n$ と $y_n$ の公約数は $x_n^2 - d y_n^2 = 1$ を割るので、$\gcd(x_n, y_n) = 1$ になります。

::: figure fig:mrdp-growth {fig=f5-mrdp-growth width=0.9}
$a = 2, 4, 10$ および $1 \le n \le 12$ の $y_n(a)$ (対数スケール)。各シーケンスはライン $(2a - 1)^{n - 1}$ と $(2a)^{n - 1}$ の間にあるため、傾きによって $a$ がわかります。
:::

::: theorem thm:mrdp-pell-solutions (すべてのソリューション)
$a \ge 2$ にしましょう。解 $(x, y) \in \mathbb{N}^2$ または $x^2 - (a^2 - 1) y^2 = 1$ は、まさに $(x_n(a), y_n(a))$ と $n \ge 0$ のペアです。
:::

::: proof
ペアはソリューションです。逆の場合は、$y$ に対して強い帰納法を使用します。このとき、$y$ より小さい 2 番目のエントリを持つすべての解は $(x_m, y_m)$ であるという不変条件を使用します。 $(x, y)$ を解決策とします。 $y = 0$の場合は$x = 1 = x_0$。 $y \ge 1$ の場合は、
$$ x' + y' \sqrt{d} = (x + y \sqrt{d})(a - \sqrt{d}) , \quad \text{that is,} \quad x' = a x - d y , \; y' = a y - x . $$
その後、上記と同じルールで $x'^2 - d y'^2 = 1$ となります。 $(a - 1)^2 < d$による$(a - 1)^2 y^2 < 1 + d y^2 = x^2$以来、$y' < y$があります。 $y \ge 1$による$x^2 = 1 + d y^2 \le a^2 y^2$以来、$y' \ge 0$があります。そして、$d < a^2$による$d^2 y^2 < a^2 (1 + d y^2) = a^2 x^2$以来の$x' > 0$。不変条件により、一部の $m$ に対して $(x', y') = (x_m, y_m)$、$x + y \sqrt{d} = (x_m + y_m \sqrt{d})(a + \sqrt{d})$ から $(x, y) = (x_{m + 1}, y_{m + 1})$ が得られます。
:::

::: lean thm:mrdp-pell-solutions
:::

@fig:mrdp-pell は、$a = 2$ の手順を示します。

::: figure fig:mrdp-pell {fig=f5-mrdp-pell width=0.9}
双曲線 $x^2 - 3 y^2 = 1$ とその解 $(1, 0)$、$(2, 1)$、$(7, 4)$、$(26, 15)$ の $\mathbb{N}^2$。各矢印は、$x + y \sqrt{3}$ に $2 + \sqrt{3}$ の単位を乗算し、$(x, y)$ を $(2x + 3y, x + 2y)$ に送信します。
:::

## 合同

::: proposition prop:mrdp-congruences (ペル列の合同式)
$a \ge 2$ と $n, t \ge 0$ とします。

1. $y_n \equiv n \pmod{a - 1}$と$y_n \equiv n \pmod 2$。
2. $b \ge 2$ と $a \equiv b \pmod c$ の場合は、$x_n(a) \equiv x_n(b)$ と $y_n(a) \equiv y_n(b) \pmod c$。
3. $1 \le m \le a$の場合は$x_n - y_n (a - m) \equiv m^n \pmod{2am - m^2 - 1}$。
4. $n \ge 1$ の場合、$n \mid t$ のときは正確に $y_n \mid y_t$、$y_n^2 \mid y_t$ は $y_n \mid t$ を意味します。
5. $n \ge 1$ の場合、$j \ge 0$ ごとに $x_{2n + j} \equiv -x_j$ と $x_{4n + j} \equiv x_j \pmod{x_n}$、$0 \le j \le 2n$ ごとに $x_{2n - j} \equiv -x_j$ と $x_{4n - j} \equiv x_j \pmod{x_n}$。
:::

::: proof
パート 1 ～ 3 では、$n = 0$ と $n = 1$ で両側が同じ値をとり、両方とも $u_{n + 1} \equiv 2a \, u_n - u_{n - 1}$ モジュロを満たしているため、$n$ で帰納法によって一致します。パート 1 では、$n + 1 = 2n - (n - 1)$ と $2a \equiv 2 \pmod{a - 1}$ ですが、モジュロ $2$ の両側は $u_{n + 1} \equiv u_{n - 1}$ を満たします。パート 2 では、$a$ と $b$ の反復は $c$ を法として一致します。パート 3 の場合、$0$ および $1$ の値は、$1$、$a - (a - m) = m$、および $m^{n + 1} = 2a \, m^n - m^{n - 1} + m^{n - 1} (m^2 - 2am + 1)$ です。

パート 4 では、$t = n l$ の場合、$y_{n(l + 1)} = x_n y_{nl} + x_{nl} y_n$ から $l$ への帰納法により $y_n \mid y_{nl}$ になります。逆に、$y_n \mid y_t$とし、$t = q n + r$を$0 \le r < n$と書きます。次に、$y_t = x_r y_{qn} + x_{qn} y_r$、つまり $y_n \mid x_{qn} y_r$ です。 $y_n$ と $x_{qn}$ を素数で割ると、$y_{qn}$ と $x_{qn}$ が除算されるため、$y_n \mid y_r$ になります。 $y_r < y_n$、$y_r = 0$、$r = 0$として。 2 番目の主張については、$t = nl$ とし、二項定理によって $(x_n + y_n \sqrt{d})^l$ を展開します。 $y_n^3$ またはそれ以上の電力の条件は、$y_n^3$ を法としてドロップアウトされるため、$y_{nl} \equiv l \, x_n^{l - 1} y_n \pmod{y_n^3}$ になります。ここで、$y_n^2 \mid y_{nl}$ は $y_n \mid l \, x_n^{l - 1}$ を与えるので、$y_n \mid l$ と $y_n \mid t$ になります。

パート 5 では、加算式により $x_{2n} = 2 x_n^2 - 1 \equiv -1$ と $y_{2n} = 2 x_n y_n \equiv 0 \pmod{x_n}$ が得られます。したがって、すべての $j \ge 0$ については $x_{2n + j} = x_{2n} x_j + d \, y_{2n} y_j \equiv -x_j$、$j \le 2n$ については $x_{2n - j} = x_{2n} x_j - d \, y_{2n} y_j \equiv -x_j$ となります。もう一度プラス記号を使用すると、$x_{4n \pm j} = x_{2n + (2n \pm j)} \equiv -x_{2n \pm j} \equiv x_j$ となります。
:::

::: lean prop:mrdp-congruences
:::

パート 5 により、$x_t \bmod x_n$ は $4n$ の周期で $t$ に周期的になります。パート 2 により、$c$ を法とする剰余は $a \bmod c$ (@fig:mrdp-congruence) にのみ依存します。

::: figure fig:mrdp-congruence {fig=f5-mrdp-congruence width=1.0}
$n \le 23$ の $x_n(3)$ および $x_n(8)$ モジュロ $5$。 $3 \equiv 8 \pmod 5$ 以降、@prop:mrdp-congruences のパート 2 により、2 つの行は一致します。どちらも長さ $6$ のブロック $1, 3, 2, 4, 2, 3$ を繰り返します。
:::

最後の事実はマティヤセビッチの議論の核心である。 @fig:mrdp-step-down が $a = 2$ に対して示すように、剰余からインデックスを回復します。

::: proposition prop:mrdp-step-down (ステップダウン補題)
$n \ge 1$、$0 < i \le n$、$0 \le j < 4n$とします。 $x_i \equiv x_j \pmod{x_n}$ の場合は、$j = i$ または $j = 4n - i$。
:::

::: proof
まず、$a = 2$と$n = 1$を除く$2 x_{n - 1} < x_n$。 $n \ge 2$ の場合、再帰により $x_n \ge (2a - 1) x_{n - 1} \ge 3 x_{n - 1}$ が得られ、$n = 1$、$x_0 = 1$、および $x_1 = a$ の場合。 $x_0 < \cdots < x_{n - 1}$ の残基は $(0, x_n / 2)$ にあり、$x_n$ の残基は $0$ になり、@prop:mrdp-congruences のパート 5 までに、$x_{n + 1}, \dots, x_{2n}$ の残基は $(x_n / 2, x_n)$ の $x_n - x_{n - 1}, \dots, x_n - x_0$ になります。したがって、$x_0, \dots, x_{2n}$ は $x_n$ を法としてペア的に不一致です。 $a = 2$ および $n = 1$ の場合、$x_0, x_1, x_2$ の残基は $1, 0, 1$ であり、唯一の一致はインデックス $0$ と $2$ の間です。

$j \le 2n$ の場合、$0 < i \le n$ によって $i$ が偶然一致しないようにするため、$j = i$ が得られます。 $2n < j < 4n$ の場合、パート 5 で $x_j \equiv x_{4n - j}$、$0 < 4n - j < 2n$ とすると、$4n - j = i$ になります。
:::

::: lean prop:mrdp-step-down
:::

::: figure fig:mrdp-step-down {fig=f5-mrdp-step-down width=1.0}
$x_3 = 26$ を使用した、$a = 2$ および $n = 3$ のステップダウン補題。上：$j = 0, \dots, 11$。下：$x_j \bmod 26$。行は対称で、$0 < j < 12$ の場合は $x_j \equiv x_{12 - j}$ で、他の残基は繰り返されないため、$j = 2$ と $j = 10$ の場合のみ $x_2 \equiv x_j$ になります。
:::

## 事実確認

::: algorithm alg:mrdp-pell (ペル列とその合同式)
入力: $a \ge 2$ およびバインドされた $N$。

1. $x_0 = 1$、$x_1 = a$、$y_0 = 0$、$y_1 = 1$ を設定し、反復計算によって $k \le N$ の $x_k, y_k$ を大きな整数で計算します。
2. $x_k^2 - d y_k^2 = 1$、加算式、$y_k$ の境界、および $N$ までのすべてのインデックスの @prop:mrdp-congruences のパート 1、3、および 4 を確認してください。パート 5 と、$4m \le N$ を使用した各 $m$ の @prop:mrdp-step-down モジュロ $x_m$ を確認してください。
:::

`CheckPell` は、$N = 50$ を使用してすべての $a \le 20$ のチェックを実行し、失敗は見つかりませんでした。`TestShift` はパート 2 をチェックします。

::: check chk:mrdp-pell
1. $x_3(3)$ と $y_3(3)$ を計算し、それらが $x^2 - 8 y^2 = 1$ を解決することを確認します。
2. $y_{10}(5) \bmod 4$とは何ですか？
3. ステップダウン補題が $i > 0$ を仮定するのはなぜですか?
:::
