---
title: 有界汎用量指定子
---

結合、論理和、および $\exists$ はディオファンティン (@prop:mrdp-closure) の関係を保ちます。有界ユニバーサル量化子 $\forall k \le y$ は $y + 1$ 条件の論理積ですが、$y$ は変数であるため、論理積には固定長がありません。有界数量化定理は、中国の剰余定理によってすべての証人を 1 つの数値にパックします。デイビス、パトナム、ロビンソンは指数関数的なディオファントス関係 [@davisputnamrobinson1961] について証明し、デイビスは [@davis1973] 以下の純粋なディオファントス形式を与えました。

::: theorem thm:mrdp-bounded (Bounded quantifier theorem) {lean="none: the proof is long and is left to a later pass"}
$P(y, u, k, x_1, \dots, x_m, a_1, \dots, a_n)$ を整数係数を持つ多項式とします。それから関係は
$$ R(y, u, a) \iff \forall k \, (1 \le k \le y \to \exists x_1 \le u \cdots \exists x_m \le u \; P(y, u, k, x, a) = 0) $$
$\mathbb{N}^{2 + n}$ はディオファンティーンです。
:::

::: proof
$C$ を $P$ の係数の絶対値の合計とし、$D$ をその次数とし、$Q = C (y + u + a_1 + \cdots + a_n + 1)^D + y + u$ とします。 $k \le y$ および $x_i \le u$ の場合、各単項式は絶対値で最大 $(y + u + \sum a_i + 1)^D$ であるため、$|P(y, u, k, x, a)| < Q$ になります。 $c, t, e_1, \dots, e_m$ が存在する場合、$R(y, u, a)$ が正確に成り立つことを示します。

1. $t = Q!$、
2. $1 + c t = \prod_{k = 1}^{y} (1 + k t)$、
3. $1 + c t$ は $\prod_{j = 0}^{u} (e_i - j)$ を $i = 1, \dots, m$ で割ります。
4. $1 + c t$ は、$P(y, u, c, e_1, \dots, e_m, a)$ を $\mathbb{Z}$ で除算します。

(1)～(4)が成立し、$k$を$1 \le k \le y$で固定するとします。 $p$ を $1 + kt$ の素因数とする。次に、$p \nmid t$、つまり $t = Q!$ なので、$p > Q$ になります。 (2)では、$p \mid 1 + ct$なので、$ct \equiv -1 \equiv kt \pmod p$と$c \equiv k \pmod p$になります。 $x_i$ を $e_i$ の $p$ モジュロの余りとします。 (3)では、$p \mid e_i - j$、一部の$j \le u < p$なので、$x_i = j \le u$になります。 (4)により、$P(y, u, k, x, a) \equiv P(y, u, c, e, a) \equiv 0 \pmod p$。 $|P(y, u, k, x, a)| < Q < p$、$P(y, u, k, x, a) = 0$として。

逆に、$k$ ごとに証人 $x_{k, i} \le u$ がいる $R(y, u, a)$ を想定します。 $t = Q!$にしましょう。 $\prod_k (1 + kt) \equiv 1 \pmod t$ なので、(2) は $c$ を定義します。モジュライ $1 + kt$ はペアごとに互いに素です。$1 + kt$ と $1 + lt$ を $k < l$ で除算する素数は $l(1 + kt) - k(1 + lt) = l - k < Q$ を除算するため、$t$ を除算しますが、これは不可能です。あと$ct \equiv kt \pmod{1 + kt}$と$\gcd(t, 1 + kt) = 1$なので$c \equiv k \pmod{1 + kt}$。中国の剰余定理により、すべての $k$ に対して $e_i \equiv x_{k, i} \pmod{1 + kt}$ を含む $e_i$ を選択します。次に、(3)の積の係数$e_i - x_{k, i}$を$1 + kt$で割って、$P(y, u, c, e, a) \equiv P(y, u, k, x_k, a) = 0 \pmod{1 + kt}$とします。モジュライはペアごとに互いに素であるため、その積 $1 + ct$ は両方を除算し、(3) と (4) が得られます。

各条件はディオファンティンです。 (1)において、$Q$は$y, u, a$の多項式、$t = Q!$は@prop:mrdp-binomialによるディオファントスです。 (2) の積は、$\prod_{k = 1}^{y} (a + bk)$ と $a = 1$ および $b = t \ge 1$ の形式になります。 (3)の商品は、$e_i \le u$の場合は$0$、$e_i > u$の場合は$(u + 1)! \binom{e_i}{u + 1}$となります。割り算はディオファンティン(@sec:mrdp-problem)です。 $\mathbb{Z}$ では、一部の $f, g \in \mathbb{N}$ に対する $P = (1 + ct)(f - g)$ を意味します。これは、負の項の向きが変わり、@prop:mrdp-closure がその部分を結合した方程式です。
:::

@fig:mrdp-bounded は、おもちゃのリレーション $\forall k \, (1 \le k \le 3 \to \exists x \; x = k^2)$ のパッキングを示しています。$Q!$ の代わりに $t = 6$ が使用されていますが、大きすぎて描画できません。

::: figure fig:mrdp-bounded {fig=f5-mrdp-bounded width=1.0}
$k = 1, 2, 3$ の $x = k^2$ の証人 $1, 4, 9$ を $t = 6$ と梱包します。モジュライは $7, 13, 19$ であり、$1 + 6c = 1729$ は $c = 288$ を与えます。これは、それらをモジュロにした $1, 2, 3$ です。証人 $e = 1681$ は $1, 4, 9$ をモジュロしたものであるため、$1729 \mid e - c^2$、3 つの条件の代わりに 1 つの条件になります。
:::

Go パッケージの `Pack` は、$c$ と $e$ を計算します。

証人のバインドされた $u$ は削除でき、$k$ は $0$ から開始できます。

::: corollary cor:mrdp-bounded (Bounded universal quantifiers) {lean="none: the proof needs the bounded quantifier theorem, which this library has not stated yet"}
$R(k, y, a) \subseteq \mathbb{N}^{2 + n}$ がディオファンティンの場合、$\{ (y, a) : \forall k \le y \; R(k, y, a) \}$ も同様です。
:::

::: proof
$R(k, y, a) \iff \exists x \, P(k, y, a, x) = 0$ にしましょう。 $\forall k \le y \, R(k, y, a)$ の場合、$u$ を $k = 0, \dots, y$ に対して選択された証人の中で最大のエントリとします。したがって、$\forall k \le y \, R$ は、$\exists u \, \forall k \le y \, \exists x \le u \, P = 0$ の場合に正確に当てはまります。 $y' = y + 1$ と $k' = k + 1$ を入れます。次に、$k'$ は $1, \dots, y'$ 上で実行され、$P(k' - 1, y' - 1, a, x)$ は $y', k', x, a$ の多項式になります。 @thm:mrdp-boundedを適用し、$u$と$y'$を投影します。
:::

デイビスは 1953 年に、すべての c.e. が重要であることを証明しました。セットの形式は $\{ a : \exists y \, \forall k \le y \, \exists x \, P(a, k, y, x) = 0 \}$ で、通常の形式は [@davis1953] です。必然的に、べき乗がディオファントスになると、その有界 $\forall$ は無害になります。デイビス、パトナム、ロビンソンは 1961 年に、すべての c.e. が重要であることを証明しました。セットは指数関数ディオファンティン [@davisputnamrobinson1961] です。ロビンソンは 1952 年に、指数関数的成長の 1 つのディオファントス関係が $m = n^k$ ディオファントス [@robinson1952] になることを示しました。 Matiyasevich は 1970 年に $v = F_{2u}$ と $F$、フィボナッチ数 [@matiyasevich1970] を発見しました。

::: check chk:mrdp-bounded
1. 証明では、なぜ $1 + kt$ のすべての素因数が $Q$ を超えなければならないのでしょうか?
2. $t = 6$ と $y = 3$ では、$c = 288$ が $c \equiv 3 \pmod{19}$ を満たすことを確認します。
3. なぜ証明にバインドされた $u$ が必要なのでしょうか?
:::
