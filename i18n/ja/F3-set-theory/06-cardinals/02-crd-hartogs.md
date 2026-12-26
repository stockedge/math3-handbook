---
title: ハートグスの定理とアレフ
---

数えられない順序数はありますか?カントールの定理は不可算集合 $\mathcal{P}(\omega)$ を与えますが、それには順序がありません。このセクションでは、各セット $A$ に対して、$A$ に注入しない順序数を構築します。証明は置換を使用しますが、選択の余地はありません。それを使って、無限の枢機卿をアレフとして順番にリストします。

## ハートグス数

::: definition def:crd-hartogs (ハートグス数)
セット $A$ の **ハートグス数** $h(A)$ は、$A$ に注入されない最小順順序数です。
:::

::: lean def:crd-hartogs
:::

このような順序数が存在することがわかれば、この定義は意味をなします。 $n$ 要素を含む有限集合 $A$ の場合、$h(A) = n + 1$。 $A = \omega$ の場合、$h(A)$ は最小の不可算順序数です。

::: theorem thm:crd-hartogs (ハートグスの定理)
各セット $A$ には、$A$ に注入されない順序数があります。ハートグス数 $h(A)$ は、$A$ に注入される順序数のセットであり、基数です。証明では選択公理は使用されません。
:::

::: proof
$W$ を、$B \subseteq A$ と $R \subseteq B \times B$ が $B$ で適切な順序になるような $(B, R)$ ペアのセットとする。 $\mathcal{P}(A) \times \mathcal{P}(A \times A)$から分離してセットとなります。 $W$ の各ペアには @thm:wo-ordinal-type による注文タイプがあり、置換するとセットが得られます。

$$
H = \{\operatorname{type}(B, R) : (B, R) \in W\}。
$$

順序数 $\alpha$ は、$A$ に注入されるとき、正確に $H$ になります。 $f \colon \alpha \to A$ が単射の場合、$f$ によって引き継がれた順序を持つイメージ $B = f[\alpha]$ は、タイプ $\alpha$ の整然としたサブセットになります。逆に、$\alpha$ が $(B, R)$ の型である場合、$\alpha$ から $B$ への同型は、$A$ への注入になります。

$H$ は順序数のセットであり、下向きに閉じられます。$\beta < \alpha$ と $\alpha$ が $A$ に注入される場合、$\beta \subseteq \alpha$ も注入されます。したがって、$H$ は順序数の推移的なセットであり、順序数 (@def:wo-ordinal) です。順序数はそれ自体のメンバーではないため、$H \notin H$ および $H$ は $A$ に注入されません。 $H$ より下の各順序数は $H$ にあり、$A$ に注入されます。したがって、$H$ は、$A$ および $H = h(A)$ に注入されない最小順順序数です。

いくつかの $\beta < h(A)$ が $h(A)$ と同数だったとします。次に、$h(A) \approx \beta$、$\beta$ が $A$ に注入されるため、$h(A)$ は $A$ に注入されます。これは false なので、$h(A)$ が初期順序数になります。
:::

::: lean thm:crd-hartogs
:::

@fig:crd-hartogs はそのアイデアを示しています。 $A$ の整った順序のサブセットの順序タイプは順序数の最初のセグメントを埋め、$h(A)$ はその後の最初の順序数です。注意が必要なステップは、$H$ セットです。 $A$ に注入されるすべての整列のクラスはセットではありませんが、それぞれが $A$ のサブセットの整列と同型であり、それらのセットのみが存在します。

::: figure fig:crd-hartogs {fig=f3-crd-hartogs width=0.8}
セットのハートグス番号 $A$。 $A$ の適切に順序付けされた各サブセット $W$ には順序タイプがあり、これらの順序タイプは順順序数の初期セグメントを形成します。 Hartogs 番号 $h(A)$ は、それらすべてを超えた最小順序であるため、$A$ には挿入されません。
:::

$A$ に順序がある場合は、$|A| < h(A)$ となり、これらの間に厳密に基数は存在しません。 $|A| < \kappa$ の場合、$\kappa$ は @prop:crd-compare によって $A$ に注入されないため、$h(A) \le \kappa$ になります。したがって、$h(\kappa)$ は、$\kappa$ よりも大きい最小基数です。 $\kappa$ の *後継枢機卿*である $\kappa^+ = h(\kappa)$ と書きます。

## アレフ

第 4 章の超有限再帰 @thm:tfr-recursion では、@prop:tfr-three-cases と同様に 3 つのケースがあり、無限基数が順番に得られます。

::: definition def:crd-aleph (アレフ)
順序数 $\alpha$ の再帰により、次のようになります。

1. $\omega_0 = \omega$;
2. $\omega_{\alpha + 1} = \omega_\alpha^+ = h(\omega_\alpha)$;
3. 極限順序数 $\lambda$ の場合は $\omega_\lambda = \sup \{\omega_\alpha : \alpha < \lambda\}$。

基数 $\omega_\alpha$ は $\aleph_\alpha$ とも書かれ、インデックス $\alpha$ を持つ **アレフ**です。
:::

::: lean def:crd-aleph
:::

$\omega_\alpha$と$\aleph_\alpha$の2つの名前は1セットです。シーケンスのドメインなど、順序数として使用する場合は $\omega_\alpha$ と書き、サイズとして使用する場合は $\aleph_\alpha$ と書きます。 @fig:crd-cardinal-line は、順序数の行の最初の 3 つを表示します。

::: figure fig:crd-cardinal-line {fig=f3-crd-cardinal-line width=1}
先頭の順序数 $\omega$、$\omega_1$、および $\omega_2$ がマークされた、行上の順序数。 $\omega$ と $\omega_1$ の間には、$\omega + 1$、$\omega \cdot 2$、$\omega^2$、$\omega^\omega$ などの可算無限順序数があります。 $\omega_1$ と $\omega_2$ の間には、サイズ $\aleph_1$ の順序数があります。
:::

::: proposition prop:crd-alephs (アレフは無限の枢機卿を列挙する)
1. 各 $\omega_\alpha$ は無限基数であり、$\alpha < \beta$ は $\omega_\alpha < \omega_\beta$ を意味します。
2. マップ $\alpha \mapsto \omega_\alpha$ は通常の機能です。
3. それぞれの無限基数は $\omega_\alpha$ で、正確に 1 つの $\alpha$ になります。
:::

::: proof
1. $\alpha$ の帰納法により、3 つのケースを使用します。順序数 $\omega$ は無限基数であり、$h(\omega_\alpha)$ は $\omega_\alpha$ より @thm:crd-hartogs だけ大きい基数です。制限 $\lambda$ の場合、$\beta < \omega_\lambda$ とし、$\beta \approx \omega_\lambda$ とします。次に、$\alpha < \lambda$ の場合は $\beta < \omega_\alpha$。 $\omega_{\alpha + 1}$ が $h(\omega_\alpha)$ として選択されるのに対して、$\omega_{\alpha + 1} \subseteq \omega_\lambda$ は $\beta \subseteq \omega_\alpha$ に挿入されます。つまり、$\omega_\lambda$ は枢機卿です。 $\omega_\alpha < \omega_{\alpha + 1}$なのでマップは厳密に増加しており、制限は至高です。

2. それはパート 1 によって厳密に増加しており、定義のケース 3 によって継続的です。 @def:tfr-normalです。

3. $\kappa$ を無限基数とします。順序数の厳密増加関数は帰納法により $\alpha \le \omega_\alpha$ を満たすため、$\kappa \le \omega_\kappa$ になります。 $\alpha$ を $\kappa \le \omega_\alpha$ の最小順順序数とします。 $\alpha = 0$の場合は$\kappa = \omega$。 $\alpha = \gamma + 1$の場合は$\omega_\gamma < \kappa$。したがって、$\kappa$ は、@prop:crd-compare、および $h(\omega_\gamma) \le \kappa$ によって $\omega_\gamma$ に注入されません。したがって、$\kappa = \omega_\alpha$。 $\alpha$ が制限の場合、$\gamma < \alpha$ ごとに $\omega_\gamma < \kappa$、つまり $\omega_\alpha \le \kappa$、そして再び $\kappa = \omega_\alpha$ となります。インデックスはパート 1 ごとに一意です。
:::

::: lean prop:crd-alephs
:::

第 2 部と第 4 章の不動点定理 @thm:tfr-fixed-point は、$\aleph_\kappa = \kappa$ を含む基本的な $\kappa$ を与えます。最小のものは、$\omega$、$\omega_\omega$、$\omega_{\omega_\omega}$ などの上限です。このような基数には、その下に $\kappa$ 個の小さな基数があります。

## 最初の不可算順序数

順序数 $\omega_1 = h(\omega)$ は、$\omega$ に注入される順序数のセット、つまり可算順序数のセットです。これは最小の不可算順序数です。第 5 章の $\omega^\omega$ や $\varepsilon_0$ などの可算順序数はそれぞれその下にあります。第 3 章では、各可算順序数が $\mathbb{Q}$ (@thm:wo-countable-in-q) のサブセットの型であることを示しました。したがって、$\omega_1$ は、$\mathbb{Q}$ の整然としたサブセットの注文タイプのセットでもあります。

$\aleph_1$ 枢機卿は、最も数えられない枢機卿です。集合 $\mathbb{R}$ は数えられないため、$\mathbb{R}$ が整った順序になると、$\aleph_1 \le |\mathbb{R}|$ になります。 F1 の連続体仮説 @rem:card-continuum-hypothesis では、$|\mathbb{R}| = \aleph_1$ となります。 ZFC はこの声明もその否定も証明していません。

::: example ex:crd-omega-one-limit ($\omega_1$ の可算数列は制限されています)
$\alpha_0, \alpha_1, \alpha_2, \dots$ を可算順序数とします。それらの最高値は、可算集合の可算和集合である和集合 $\bigcup_n \alpha_n$ です。各 $n$ に対して全単射 $f_n \colon \omega \to \alpha_n$ を選択すると、@prop:card-countable-union の証明により可算になります。したがって、最高値は可算順序数であり、$\omega_1$ の下にあります。第 8 章では、この性質を $\omega_1$ 規則性と呼んでいます。
:::

::: check chk:crd-hartogs
1. $h(\{a, b, c\})$とは何ですか？ $h(\omega + 5)$とは何ですか?
2. @thm:crd-hartogs の証明の集合 $H$ が順序数であるのはなぜですか?
3. $\omega_\omega$は後継枢機卿でしょうか？極限順序数ですか？
:::
