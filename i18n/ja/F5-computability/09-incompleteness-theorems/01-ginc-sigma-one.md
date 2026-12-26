---
title: シグマワンの公式
---

F2は、$\mathsf{Q}$が各有界文(@prop:pa-delta-zero-absolute)を決定することを示しました。有界数式の前にある 1 つの無界有 $\exists$ は、この半分を保持します。$\mathsf{Q}$ は、文が true である場合は常に文を証明します。この半分は、この章の証明で使用されるものです。

::: definition def:ginc-sigma-one ($\Sigma_1$ 式)
$\mathcal{L}_A$ の **$\Sigma_1$ 式**は、$\varphi$ が制限された式 $\exists y_1 \cdots \exists y_n \, \varphi$ (@def:pa-delta-zero) です。 $\Pi_1$ 式は、$\varphi$ が制限された形式 $\forall y_1 \cdots \forall y_n \, \varphi$ の 1 つです。関係 $R \subseteq \mathbb{N}^k$ は、$\Sigma_1$ 式が $\mathfrak{N}$ で定義されている場合、$\Sigma_1$ になります。
:::

::: lean def:ginc-sigma-one
:::

$\Sigma_1$ 式の否定は、$\Pi_1$ 式と同等です。式 $\exists a \, \exists b \, (x = a \cdot a + b \cdot b)$ は 2 つの平方和を定義します。これは $\Sigma_1$ であり、$a$ と $b$ は最大でも $x$ であるため、有界式にも相当します。式 $\exists x \, (x \cdot x = \overline{49})$ は $\Sigma_1$ 文です。 @fig:ginc-sigma-one は、証人 $7$ までそのインスタンス $x = 0, 1, 2, \dots$ をチェックします。

::: figure fig:ginc-sigma-one {fig=f5-ginc-sigma-one width=1.0}
$\Sigma_1$文を検索でチェックします。 $\exists x \, (x \cdot x = \overline{49})$ の場合、$x = 0, 1, 2, \dots$ に対して有界部分 $x \cdot x = \overline{49}$ が決定され、検索は証人 $7$ で停止します。 $\exists x \, (x \cdot x = \overline{50})$の場合、それは決して止まりません。
:::

::: theorem thm:ginc-sigma-one-complete ($\Sigma_1$-completeness) {lean="none: Mathlib has no proof system for first order logic"}
$\mathfrak{N}$ で真となるすべての $\Sigma_1$ 文は、$\mathsf{Q}$ で証明可能です。
:::

::: proof
$\exists y_1 \cdots \exists y_n \, \varphi$ を true とし、$\varphi$ を制限します。次に、$m_1, \dots, m_n$ の場合は $\mathfrak{N} \models \varphi[m_1, \dots, m_n]$ です。 @prop:pa-delta-zero-absolute、$\mathsf{Q} \vdash \varphi(\bar{m}_1, \dots, \bar{m}_n)$ による。ここで、${\exists}\mathrm{I}$ を $n$ 回使用すると、$\mathsf{Q} \vdash \exists y_1 \cdots \exists y_n \, \varphi$ が得られます。
:::

このプロパティは **$\Sigma_1$-完全性** です。 $\mathfrak{N} \models \mathsf{Q}$ なので、その逆も成り立ちます。つまり、$\Sigma_1$ 文は、それが真である場合、$\mathsf{Q}$ で正確に証明可能です。同じことが、定理が真である各一貫した理論 $T \supseteq \mathsf{Q}$ (たとえば、$\mathsf{PA}$) にも当てはまります。

$\Pi_1$ 文にはそのようなものは何も当てはまりません。真の $\Pi_1$ 文 $\forall y \, \varphi(y)$ には無限に多くの真のインスタンスがあり、それぞれに証明がありますが、これらの証明を合計すると 1 つの証明にはなりません。 @sec:ginc-halting は、すべての一貫した理論 $T \supseteq \mathsf{Q}$ が c.e. であることを示しています。公理は、$\Pi_1$ 文に相当するいくつかの真の文を見逃します。非対称性は @thm:cenum-complement の非対称性です。真の $\Sigma_1$ 文は c.e. であり、その否定は非対称であることが判明します。

@thm:ginc-sigma-one-complete の証明自体がアルゴリズムです。タプル $(m_1, \dots, m_n)$ をペアの順序で検索すると証人が見つかり、@alg:pa-delta-zero がそれを確認します。パッケージ `examples/F5/arith` は、`Search` でこれを行います。文 $\exists x \, \exists y \, (x \cdot y = \overline{91} \wedge \bar{1} < x \wedge \bar{1} < y)$ の場合、コード $217$ でペア $(13, 7)$ に到達します。

::: check chk:ginc-sigma-one
1. $\forall x < \bar{5} \, \exists y \, (x + y = \bar{5})$ は $\Sigma_1$ 式ですか? 1個に相当するのでしょうか？
2. $\mathsf{Q}$ は $\exists x \, (S(x) = \bar{3})$ を証明しますか?
3. $\exists x \, (S(x) = 0)$ という文は $\Sigma_1$ です。 $\mathsf{Q}$はそれを証明しますか？
:::
