---
title: テネンバウムの定理
---

$\mathsf{PA}$ の可算非標準モデル (@thm:pa-nonstandard-exists) が存在し、それぞれが $\mathbb{N}$ をユニバースとするコピーを持っています。 F2 は、それらはどれも計算できないと述べました (@thm:pa-tennenbaum)。これは **テネンバウムの定理** であり、このセクションでは追加のためにそれを証明します。証明は、1 つの非標準要素にコード化された分離不可能なペアです。

$p_x$ を $x$ 番目の素数とし、$p_0 = 2$ とします。そのグラフは定義可能であり、$\mathsf{PA}$ は以下で使用される素数に関する事実、つまり剰余による除算 (@prop:pa-division)、および積を割る素数が因数を割るというユークリッドの補題を証明します。 $\varphi(x)$ を、場合によってはパラメーターを含む式とします。 $N$ の帰納法により、$\mathsf{PA}$ は、一部の $a$ がすべての $x$ に対して $p_x \mid a \leftrightarrow (x < N \wedge \varphi(x))$ を持つことを証明します。 $N = 0$ の場合は、$a = 1$ を使用します。ステップでは、$\varphi(N)$ が失敗した場合は $a$ を維持し、それが成立した場合は $a \cdot p_N$ を取得します。ユークリッドの補題により、$p_x \mid a$ または $x = N$ の場合は $p_x \mid a \cdot p_N$ になります。

::: theorem thm:ginc-tennenbaum (Tennenbaum's theorem) {lean="none: the proof needs the coding of finite sets inside a nonstandard model, and it is long"}
$\mathfrak{M}$ を、ユニバースが $\mathbb{N}$ である $\mathsf{PA}$ の非標準モデルとする。この場合、加算 $+^{\mathfrak{M}}$ は計算できません。
:::

::: proof
$A$ と $B$ を、$\theta_A$、$\theta_B$ が境界のある $\exists w \, \theta_A(x, w)$ と $\exists w \, \theta_B(x, w)$ によって定義される、帰納的に分離できない @thm:cenum-inseparable のセットとする。 $\delta(y)$ を有界式とする
$$ \forall x < y \; \neg \bigl( \exists w < y \; \theta_A(x, w) \wedge \exists w < y \; \theta_B(x, w) \bigr) . $$
各 $n$ について、文 $\delta(\bar{n})$ は true、$A \cap B = \emptyset$ なので、@prop:pa-delta-zero-absolute による $\mathfrak{M} \models \delta(\bar{n})$ になります。オーバースピル (@thm:pa-overspill)、一部の非標準 $N$ の場合は $\mathfrak{M} \models \delta(N)$。すべての $x$ に対して $a \in \mathfrak{M}$ と $p_x \mid a \leftrightarrow (x < N \wedge \exists w < N \, \theta_A(x, w))$ を取り、$C = \{ n : \mathfrak{M} \models p_{\bar{n}} \mid a \}$ にします。

$C$ は、$A$ を $B$ から分離します。 $n \in A$を証人$w$にしましょう。次に、$\mathfrak{M} \models \theta_A(\bar{n}, \bar{w})$、$N$ は規格外なので $\bar{n}, \bar{w} < N$、つまり $n \in C$。 $n \in B$にしましょう。 $\mathfrak{M} \models \exists w < N \, \theta_B(\bar{n}, w)$ と同様に、$\delta(N)$ は $\exists w < N \, \theta_A(\bar{n}, w)$ および $n \notin C$ を禁止します。したがって、$C$ は決定できません。

ここで、$+^{\mathfrak{M}}$ が計算可能であると仮定します。数値は計算可能です。$\bar{n}^{\mathfrak{M}}$ は、固定数 $\bar{1}^{\mathfrak{M}}$ のコピー $n$ の合計です。 $\mathfrak{M}$、$a = q \cdot \bar{p}_n + r$と$r < \bar{p}_n$、$r$を分割すると、@prop:pa-numeralsによる$\bar{0}, \dots, \overline{p_n - 1}$の1つになります。ここで、$q \cdot \bar{p}_n$ は、$q$ の $p_n$ コピーの合計です。したがって、$+^{\mathfrak{M}}$ で計算された $a = q + \dots + q + \bar{j}$ を使用した $q \in \mathbb{N}$ および $j < p_n$ の検索は停止し、$j = 0$ になると正確に $n \in C$ になります。これで$C$と矛盾が決まります。
:::

@fig:ginc-tennenbaum が証拠を描きます。 Tennenbaum は、$\cdot^{\mathfrak{M}}$ (@thm:pa-tennenbaum) [@tennenbaum1959] も計算可能ではないことを証明しました。 2 番目の要素 $b$ は、$x < N$ を $p_x \nmid a$ でコード化します。各 $n$ について、$a$ と $b$ の 1 つが製品 $\bar{p}_n \cdot c$ であり、$\cdot^{\mathfrak{M}}$ で検索するとどれが見つかります。追加の作業は、$+$ [@kaye1991] を使用せずに、数字 $\bar{p}_n$ に到達することです。

::: figure fig:ginc-tennenbaum {fig=f5-ginc-tennenbaum width=1.0}
非標準モデル: 標準数値、次に非標準数値のブロック。オーバースピルにより、非標準の $N$ が得られ、その下では $A$ と $B$ は互いに素なままとなり、1 つの要素 $a$ は、それを分割する素数によって $N$ の下の $A$ をコード化します。標準番号 $n$ と $p_n \mid a$ は、$A$ を含み、$B$ を欠いたセット $C$ を形成します。
:::

非標準モデルの順序は別の問題です。そのタイプは、$\mathbb{N}$ の後に $\mathbb{Z}$ の $\mathbb{Q}$ コピーが続くもの (@thm:pa-order-type) で、プログラムはこのタイプの順序を計算できます。したがって、モデルには計算可能な次数を含めることはできますが、計算可能な加算を含めることはできません。同型写像までは、プログラムで計算できる $\mathsf{PA}$ のモデルは標準モデルだけです。

::: check chk:ginc-tennenbaum
1. $N$ が非標準であるという証拠はどこにありますか?
2. $+^{\mathfrak{M}}$ が計算可能であるのに、$n$ から $\bar{n}^{\mathfrak{M}}$ が計算できるのはなぜですか?
3. $+^{\mathfrak{M}}$ の場合、後継関数 $S^{\mathfrak{M}}$ は計算可能ですか?
:::
