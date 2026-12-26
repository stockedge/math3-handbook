---
title: モノイドオブジェクト
---

このセクションでは、モノイド範疇のモノイドを定義します。モノイド、リング、代数、位相モノイド、および第 8 章のモナドがインスタンスです。

## 定義

[[monoid]] $M$ (@def:cat-monoid) の公理はマップ間の方程式です。乗算はマップ $\mu \colon M \times M \to M$、単位はマップ $\eta \colon 1 \to M$、結合性は 2 つのマップ $(M \times M) \times M \to M$ が一致することを示します。これらの方程式は、各モノイダル カテゴリで意味を成します。

::: definition def:mcc-monoid-object (モノイドオブジェクト)
$\mathcal{C}$ をモノイダル圏とする。 $\mathcal{C}$ の **モノイド オブジェクト** $(M, \mu, \eta)$ は、次のような射 $\mu \colon M \otimes M \to M$ および $\eta \colon I \to M$ を持つオブジェクト $M$ です。
$$ \mu \circ (\mu \otimes 1_M) = \mu \circ (1_M \otimes \mu) \circ \alpha_{M, M, M} , \qquad \mu \circ (\eta \otimes 1_M) = \lambda_M , \qquad \mu \circ (1_M \otimes \eta) = \rho_M . $$
モノイドオブジェクト $f \colon (M, \mu, \eta) \to (N, \mu', \eta')$ の射は、$f \circ \mu = \mu' \circ (f \otimes f)$ および $f \circ \eta = \eta'$ を伴う射 $f \colon M \to N$ です。
:::

::: lean def:mcc-monoid-object
:::

@fig:mcc-monoid-object が示すように、最初の方程式は結合法則であり、他の 2 つは単位法則です。対称モノイダル圏では、$\mu \circ \sigma_{M, M} = \mu$ の場合、モノイド オブジェクトは可換です。

::: figure fig:mcc-monoid-object {fig=f6-mcc-monoid-object width=0.95}
モノイド オブジェクトの結合図と、$(\mathsf{Ab}, \otimes, \mathbb{Z})$ のモノイド オブジェクトとしてのリング $\mathbb{Z}/6$。左: 乗算 $\mu \colon M \otimes M \to M$ を持つモノイド オブジェクト $M$ の場合、$M \otimes M$ の $M M$ と書かれ、$(M M) M$ から $M$ への 2 つのパスは等しい。ユニット $\eta \colon I \to M$ は、ユニターを使用してさらに 2 つの方程式を満たします。右：$\mathbb{Z}/6$の九九。写像 $(a, b) \mapsto a b$ は双線形なので準同型 $\mu \colon \mathbb{Z}/6 \otimes \mathbb{Z}/6 \to \mathbb{Z}/6$ となり、単位は $\eta(1) = 1$ となります。プログラムは、すべての要素の双線形性、結合性、および単位則をチェックします。また、式 $\mathbb{Z}/m \otimes \mathbb{Z}/n \cong \mathbb{Z}/\gcd(m, n)$ により、$\mathbb{Z}/6 \otimes \mathbb{Z}/6$ に 6 つの要素があること、およびジェネレーター $1 \otimes 1$ の次数が $6$ であることもチェックします。
:::

::: theorem thm:mcc-monoid-objects (4 つのカテゴリのモノイドオブジェクト)
1. $(\mathsf{Set}, \times, 1)$ のモノイド オブジェクトはモノイドです。
2. $(\mathsf{Ab}, \otimes, \mathbb{Z})$ のモノイド オブジェクトはリングです。
3. $(\mathsf{Vect}_K, \otimes, K)$ のモノイドオブジェクトは、$K$ 上の代数です。
4. $(\mathsf{Top}, \times, 1)$ のモノイド オブジェクトはトポロジカル モノイド、つまり連続乗算を伴うモノイドです。

いずれの場合も、モノイドオブジェクトの射は準同型射であり、パート 4 の連続射です。
:::

::: proof
1. マップ $\mu \colon M \times M \to M$ は二項演算であり、マップ $\eta \colon 1 \to M$ は要素 $e = \eta(\ast)$ です。要素 $((a, b), c)$ では、@def:mcc-monoid-object の結合法則は $(a b) c = a (b c)$ となります。 $(\ast, a)$ では、最初の単位則は $e a = a$ を読み取り、2 番目の単位則は $a e = a$ を与えます。したがって、モノイドオブジェクトはモノイドです。 $f$ の 2 つの条件は、$f(a b) = f(a) f(b)$ および $f(e) = e'$ となります。
2. アーベル群のテンソル積の普遍的性質により、準同型写像 $\mu \colon M \otimes M \to M$ は双加法写像 $M \times M \to M$、つまり両側の加算に分布する乗算です。準同型 $\eta \colon \mathbb{Z} \to M$ は要素 $1_M = \eta(1)$ によって与えられます。結合法則は、乗算が結合的である場合に、ジェネレーター $(a \otimes b) \otimes c$ に適用されます。 $1 \otimes a$ の最初の単位則は $1_M a = a$ を読み取り、双加成性によりすべての $n \otimes a$ に成り立ちます。したがって、モノイドオブジェクトは単位を持つリングであり、射はリング準同型です。
3. $K$ 上の双線形マップに関する同じ引数は、$1_M = \eta(1)$ 単位の双線形である $M$ 上の結合乗算を与えます。これは $K$ の代数です。
4. パート 1 の議論が適用されます。ポイントからのマップは連続しているため、新しい条件は $\mu$ が連続していることだけです。
:::

::: lean thm:mcc-monoid-objects
:::

可換モノイド オブジェクトは、可換モノイド、可換環、および可換代数です。 $\mathbb{Z}/6 \otimes \mathbb{Z}/6$ は生成元 $1 \otimes 1$ で周期的であるため、基 $\mathbb{Z}/6$ 上の環構造は $k = \mu(1 \otimes 1)$ によって与えられ、これは単位でなければなりません。 @fig:mcc-monoid-object は $k = 1$ の場合を示します。

公理のチェックが示すように、緩やかなモノイド 関手 $(F, \varphi, \varphi_0)$ は、モノイド オブジェクト $(M, \mu, \eta)$ をモノイド オブジェクト $(F(M), F(\mu) \circ \varphi_{M, M}, F(\eta) \circ \varphi_0)$ に送信します。 3 つの例が続きます。

1. @prop:mcc-free-strong の自由ベクトル空間関手は、モノイド $M$ を $e_m e_n = e_{m n}$ を使用して代数 $K^{(M)}$ に送信します。群 $G$ の場合、これは $G$ の群代数です。
2. 忘却関手 $\mathsf{Vect}_K \to \mathsf{Set}$ は、$K$ 上の代数を乗法モノイドに送信します。
3. @sec:mcc-coherence の強力なモノイド関手 $M \mapsto M \times -$ は、モノイド $M$ をモナドである $\mathsf{Set}$ のエンド関手内のモノイド オブジェクトに送信します。

## モノイドオブジェクトとしてのモナド

エンド関手 $[\mathcal{C}, \mathcal{C}]$ と $F \otimes G = F \circ G$ は、厳密なモノイド カテゴリ (@sec:mcc-monoidal) を形成します。モノイド オブジェクトには、自然変換 $\mu \colon T \circ T \Rightarrow T$ および $\eta \colon 1_{\mathcal{C}} \Rightarrow T$ を備えた関手 $T \colon \mathcal{C} \to \mathcal{C}$ があります。

::: theorem thm:mcc-endofunctor-monads (モナドはモノイドオブジェクトです)
$\mathcal{C}$ をカテゴリとします。トリプル $(T, \eta, \mu)$ は、まさに $(T, \mu, \eta)$ が $([\mathcal{C}, \mathcal{C}], \circ, 1_{\mathcal{C}})$ のモノイド オブジェクトである場合、$\mathcal{C}$ (@def:mnd-monad) 上のモナドです。
:::

::: proof
モノイド範疇は厳密であるため、$\alpha$、$\lambda$、および $\rho$ は恒等式です。射の積は、$\theta \colon F \Rightarrow F'$ および $\psi \colon G \Rightarrow G'$ (@def:fnt-horizontal) に対する $(\theta \ast \psi)_X = F'(\psi_X) \circ \theta_{G(X)}$ の水平合成です。それで
$$ (\mu \otimes 1_T)_X = T(1_{T(X)}) \circ \mu_{T(X)} = \mu_{T(X)} , \qquad (1_T \otimes \mu)_X = T(\mu_X) . $$
$(\eta \otimes 1_T)_X = \eta_{T(X)}$と$(1_T \otimes \eta)_X = T(\eta_X)$も同様です。オブジェクト $X$ では、@def:mcc-monoid-object の 3 つの方程式は次のようになります。
$$ \mu_X \circ \mu_{T(X)} = \mu_X \circ T(\mu_X) , \qquad \mu_X \circ \eta_{T(X)} = 1_{T(X)} , \qquad \mu_X \circ T(\eta_X) = 1_{T(X)} , $$
これらは @def:mnd-monad の法則です。 2 つの自然変換は、そのコンポーネントが等しい場合には等しいため、2 つの条件セットが一致します。
:::

::: lean thm:mcc-endofunctor-monads
:::

これが、「モナドはエンド関手の範疇におけるモノイドである」というフレーズの意味です。 @fig:mcc-endofunctors は、上記の 3 番目のインスタンスで得られる、モノイド $M$ のモナド $T = M \times -$ の結合法則を追跡します。その乗算は $\mu_X(m, (n, x)) = (m n, x)$ で、単位は $\eta_X(x) = (e, x)$ です。

::: figure fig:mcc-endofunctors {fig=f6-mcc-endofunctors width=0.95}
モナドは、モノイド $M$ のモナド $T = M \times -$ について示されている、構成を持つエンド関手内のモノイド オブジェクトです。左: モノイド オブジェクトとしての $\mu \colon T T \to T$ の結合性。ここで、$T T$ は複合 $T \circ T$ です。射 $\mu \otimes 1_T$ は水平合成 $\mu T$ であり、$1_T \otimes \mu$ は $T \mu$ です。右: 集合 $X = \{a, b\}$ 上の、加算中の $M = \mathbb{Z}/3$ に対する $\mathsf{Set}$ 上のモナド $T = M \times -$。 $T T T(X)$ の要素 $(1, (2, (0, a)))$ は、両方のパスで $(0, a)$ に移動します。プログラムは、$T T T(X)$ のすべての $54$ 要素の両方のパスと、$\eta(x) = (0, x)$ の単位則をチェックします。また、$\{0, 1, 2\}$ 上のすべての $3^9$ バイナリ操作も実行されます。モナドの法則は、そのうちの $11$ に対して、つまり $0$ を単位とする結合演算に対して成立します。
:::

図の最後のチェックは、小さい場合の逆を示しています。第 8 章のリスト モナドもモノイド オブジェクトであり、その乗算によりリストのリストが平坦化されます。

::: check chk:mcc-monoid-objects
1. オブジェクトが 2 つの要素の集合である $(\mathsf{Set}, \times, 1)$ のすべてのモノイド オブジェクトを同型射出まで検索します。
2. モノイド $M = \{1, x\}$ に対する代数 $K^{(M)}$ を $x^2 = 1$ で書き、それに基づいてその乗算を求めます。
3. $M = \mathbb{Z}/3$ を持つモナド $T = M \times -$ の場合、要素 $(2, (2, (1, b)))$ で $\mu_X \circ T(\mu_X)$ を計算します。
:::
