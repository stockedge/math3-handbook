---
title: べき乗はディオファントスです
---

多項式の次数は固定されているため、最大でも入力の固定累乗のように増加します。関係 $m = n^k$ はそれらのどれよりも速く成長し、ペル シーケンスにより多項式システムでそれをすべて同じように表現できます。

::: definition def:mrdp-exponential-diophantine (指数ディオファントス関係)
**指数ディオファントス関係**は、$R(a) \iff \exists x_1 \cdots \exists x_k \, E(a, x) = F(a, x)$ 形式の関係 $R \subseteq \mathbb{N}^n$ です。ここで、$E$ と $F$ は、$+$、$\cdot$、および $u^v$ によって、$\mathbb{N}$ の変数と定数から構築されます。
:::

::: lean def:mrdp-exponential-diophantine
:::

各ディオファントス関係は指数関数的ディオファントスです。次の定理はその逆を示します。各部分項 $u^v$ を、最も内側から最初に、新しい未知の $w$ と $w = u^v$ で置き換え、@prop:mrdp-closure を使用します。

::: theorem thm:mrdp-exponential (べき乗はディオファントスです)
関係 $\{ (a, k, y) : a \ge 2, \, k \ge 1, \, y = y_k(a) \}$ と関係 $\{ (m, n, k) : m = n^k \}$ はディオファントスです。したがって、すべての指数関数的なディオファントス関係はディオファントスです。
:::

::: proof
ステップ 1. すべての未知数の範囲は $\mathbb{N}$ および $d = a^2 - 1$ です。 $a \ge 2$ と $k \ge 1$ について、未知数がある場合に $y = y_k(a)$ が正確に成り立つことを示します。
$$ \begin{gathered} x^2 - d y^2 = 1 , \quad u^2 - d v^2 = 1 , \quad s^2 - (b^2 - 1) t^2 = 1 , \quad v = (r + 1) y^2 , \\ b = 1 + 4 p y = a + q u , \quad s = x + c u , \quad t = k + 4 w y , \quad y = k + e . \end{gathered} $$
式は(1)から(8)の順に書きます。制約 $a \ge 2$ および $k \ge 1$ は、$a = g + 2$ および $k = h + 1$ です。

方程式が成り立つと仮定します。一部の $i, n, j$ については、@thm:mrdp-pell-solutions、$(x, y) = (x_i, y_i)$、$(u, v) = (x_n, y_n)$、および $(s, t) = (x_j(b), y_j(b))$ によって表されます。ここで、$x_i$ は $x_i(a)$ を表します。 (5) は $b \ge a \ge 2$ を与えます。 (8) では、$y \ge 1$ なので、$i \ge 1$ になります。 (4) により、$y_i^2 \mid y_n$ と $v > 0$ となるため、$n \ge 1$、@prop:mrdp-congruences のパート 4 により、$y \mid n$ が得られます。したがって、$i \le y_i \le n$。 (5) とパート 1 により、$t \equiv j \pmod{4y}$ となるため、(7) により $j \equiv k \pmod{4y}$ になります。 (5) とパート 2 では $s \equiv x_j \pmod u$、つまり (6) では $x_j \equiv x_i \pmod{x_n}$ になります。 $j'$ を $j$ の $4n$ モジュロの余りとします。次に、パート 5 により $x_{j'} \equiv x_j$、@prop:mrdp-step-down は $j' = i$ または $j' = 4n - i$ になります。 $4y \mid 4n$、$k \equiv \pm i \pmod{4y}$として。 $1 \le i \le y$ と $1 \le k \le y$ であるため、$k \equiv -i$ は不可能であり、$k \equiv i$ では $k = i$ が強制法されます。つまり$y = y_k(a)$。

逆に、$y = y_k(a)$ と $x = x_k(a)$ とします。 $N = 2ky$、$u = x_N$、$v = y_N$ を考えてみましょう。パート 4 の証明からの合同 $y_{kl} \equiv l \, x_k^{l - 1} y_k \pmod{y_k^3}$ と $l = 2y$ は $y^2 \mid v$ を与え、$v \ge 1$ は $r$ を与えます。パート 1 では $v$ は偶数なので、$u^2 = 1 + d v^2$ は奇数になり、$y \mid v$ と $\gcd(u, v) = 1$ なので $\gcd(u, y) = 1$ になります。中国の剰余定理により、$b \ge a$ と $b \equiv 1 \pmod{4y}$ および $b \equiv a \pmod u$ があり、$p$ および $q$ が得られます。 $s = x_k(b)$と$t = y_k(b)$としましょう。次に、パート 1 による $t \equiv k \pmod{4y}$、および $t \ge k$ により、$w$ が得られます。また、パート 2 では $s \equiv x \pmod u$、$x_k(a)$ が $a$ とともに増加するため、$s \ge x$ となり、$c$ になります。最後に$e = y - k \ge 0$。

ステップ 2. $n, k \ge 1$、$z = y_{k + 1}(n + 1)$、$a = z + n^2 + 1$、$M = 2an - n^2 - 1$ とします。次に、ベース $n + 1$ のバインドされた $(2a - 1)^k \le y_{k + 1}(a)$ による $n^k < (2n + 1)^k \le z < M$。 @prop:mrdp-congruences と $m = n \le a$ のパート 3 は $x_k(a) - y_k(a)(a - n) \equiv n^k \pmod M$ になります。したがって、$m = n^k$ は、$z, a, M, x, y, f, g, h$ と $z = y_{k + 1}(n + 1)$、$a = z + n^2 + 1$、$M = 2an - n^2 - 1$、$x = x_k(a)$、$y = y_k(a)$、および $z, a, M, x, y, f, g, h$ が存在する場合に正確に当てはまります。
$$ x + y n + M f = m + y a + M g , \qquad m + h + 1 = M . $$
2 番目の方程式は $m < M$ と言い、最初の方程式は $m \equiv x - y(a - n) \pmod M$ と言い、$m$ を固定します。関係 $z = y_{k + 1}(n + 1)$ と $y = y_k(a)$ はステップ 1 によりディオファンティンになり、$x = x_k(a)$ に $x^2 - d y^2 = 1$ が追加されます。 $n = 0$ または $k = 0$ の場合は、$k = 0$ の場合は $m = 1$、$n = 0 < k$ の場合は $m = 0$ になります。すべてのケースを@prop:mrdp-closureで結合します。
:::

::: lean thm:mrdp-exponential
:::

証人は巨大です。 $a = 2$ および $k = 2$ の場合、`PellWitness` は $y = 4$、$N = 16$、$u = 708158977$、$b = 10622384657$ を与え、$s$ は $21$ 桁になります。 $2^3$ の場合、`PowWitness` は $z = 204$、$a = 209$、$M = 831$、$x = 36516689$、$y = 174723$、$f = 0$、$g = 420$、$h = 822$ になります。

## 二項、階乗、積

::: proposition prop:mrdp-binomial (Binomials, factorials, products) {lean="none: the proof is long and is left to a later pass"}
次の関係はディオファンティンです: $m = \binom{n}{k}$; $m = x!$; $m = \prod_{k = 1}^{y} (a + b k)$ と $b \ge 1$;および $a \preceq b$。これは、$a$ の各 2 進数字 $1$ が、$b$ の数字 $1$ であることを意味します。
:::

::: proof
二項式。 $u = 2^n + 1$ にしましょう。次に、$(u + 1)^n = \sum_i \binom{n}{i} u^i$、それぞれの $\binom{n}{i} \le 2^n < u$、つまり $\binom{n}{k}$ は、ベース $u$ の $(u + 1)^n$ の $k$ の位の桁です。したがって、一部の $u, v, w$ では、$u = 2^n + 1$、$(u + 1)^n = w u^{k + 1} + m u^k + v$、$v < u^k$、および $m < u$ のときは、正確に $m = \binom{n}{k}$ になります。これは指数関数的なディオファンティンなので、@thm:mrdp-exponential によるディオファンティンです。

階乗。 $r > (2x)^{x + 1}$ にしましょう。それから
$$ \frac{r^x}{\binom{r}{x}} = \frac{x!}{\prod_{i < x} (1 - i / r)} \le \frac{x!}{1 - x^2 / r} = x! + \frac{x! \, x^2}{r - x^2} < x! + 1 , $$
$x \ge 1$ には $\prod_{i < x} (1 - i/r) \ge 1 - x^2 / r$ と $x! \, x^2 + x^2 < (2x)^{x + 1}$ を使用します。つまり、$x! = \lfloor r^x / \binom{r}{x} \rfloor$、つまり $m \binom{r}{x} \le r^x < (m + 1) \binom{r}{x}$ と $r = (2x)^{x + 1} + 1$ です。これは$x = 0$にも当てはまります。

製品。 $M = b (a + b y)^y + 1$ とすれば、$\gcd(b, M) = 1$ となり、$b q \equiv a \pmod M$ を伴う $q$ になります。それから
$$ b^y \, y! \binom{q + y}{y} = \prod_{k = 1}^{y} (b q + b k) \equiv \prod_{k = 1}^{y} (a + b k) \pmod M , $$
そして製品は$M$未満です。したがって、これは $M$ を法とした $b^y y! \binom{q + y}{y}$ の余り、最初の 2 つの部分によるディオファントス条件です。

マスキング。この$a \preceq b$は、第9章の式$x \preceq y$、つまり$x \le y$ではありません。ルーカスの定理では、$\binom{b}{a} \equiv \prod_i \binom{b_i}{a_i} \pmod 2$ となります。ここで、$a_i$ と $b_i$ は 2 進数の [@lucas1878] です。 $(1 + X)^2 \equiv 1 + X^2$以降、$(1 + X)^b \equiv \prod_i (1 + X^{2^i})^{b_i} \pmod 2$に続きます。係数 $\binom{0}{1}$ は $0$ で、その他は $1$ であるため、$\binom{b}{a}$ が奇数の場合は正確に $a \preceq b$、つまり、一部の $w$ では $\binom{b}{a} = 2w + 1$ になります。
:::

Go パッケージは、$n \le 20$、$x \le 12$、および $a, b, y \le 6$ の直接計算に対して 3 つの式をチェックし、$a, b \le 64$ のビットごとのテストに対して $a \preceq b$ をチェックします。

::: check chk:mrdp-exponential
1. ステップ 1 では、どの方程式が $j \equiv k \pmod{4y}$ を強制法し、どの方程式が $x_j \equiv x_i \pmod u$ を強制法しますか?
2. $5 \preceq 13$ですか？ $\binom{13}{5} \bmod 2$を計算します。
3. 二項トリックに $u > 2^n$ が必要なのはなぜですか?
:::
