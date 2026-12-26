---
title: それ自体で動作するカテゴリ
---

関手は括弧なしで構成されます。$(F \circ G) \circ H$ と $F \circ (G \circ H)$ は同じ関手です。 $\otimes$ が合成になるように、モノイダル圏のオブジェクトを関手で置き換えることはできますか?

## ケイリーのモノイド定理

$M$ をモノイドとします。各 $a \in M$ はマップ $L_a \colon M \to M$、$L_a(x) = ax$ を与えます。次に、$L_a \circ L_b = L_{ab}$、$L_a(1) = a$ となるため、要素が異なればマップも異なります。 $f \colon M \to M$ のどのマップが $L_a$ の形式を持っていますか?まさに、
$$ f(xy) = f(x) \, y \qquad \text{for all } x, y \in M . $$ {#eq:mlch-equivariant}
マップ $L_a$ は $a(xy) = (ax)y$ であるため、これを満たします。逆に、$x = 1$を@eq:mlch-equivariantに入れます。次に、$f(y) = f(1) \, y$、つまり $f = L_a$ と $a = f(1)$。したがって、$M$ は、右からの乗算で可換となるマップのモノイドと同型です。そのモノイドでは、積は合成です。

次に、モノイド カテゴリ $\mathcal{C}$ に対して同じことを行います。マップ $f$ は関手 $F \colon \mathcal{C} \to \mathcal{C}$ になります。方程式 @eq:mlch-equivariant は同型写像 $F(X) \otimes Y \to F(X \otimes Y)$ となり、独自のルールを持つデータの一部になります。

## モジュールエンド関手

::: definition def:mlch-module-endofunctor (モジュールエンドファンクタ)
$\mathcal{C}$ をモノイダル圏とする。 $\mathcal{C}$ の *モジュールエンド関手* は、関手 $F \colon \mathcal{C} \to \mathcal{C}$ と自然同型 $\gamma_{X, Y} \colon F(X) \otimes Y \to F(X \otimes Y)$ のペア $(F, \gamma)$ です。
$$ F(\alpha_{X, Y, Z}) \circ \gamma_{X \otimes Y, Z} \circ (\gamma_{X, Y} \otimes 1_Z) = \gamma_{X, Y \otimes Z} \circ \alpha_{F(X), Y, Z} , $$ {#eq:mlch-モジュール-ペンタゴン}
$$ F(\rho_X) \circ \gamma_{X, I} = \rho_{F(X)} $$ {#eq:mlch-モジュールユニット}
すべてのオブジェクト $X$、$Y$、および $Z$。射 $\theta \colon (F, \gamma) \to (F', \gamma')$ は、次のような自然変換 $\theta \colon F \Rightarrow F'$ です。
$$ \theta_{X \otimes Y} \circ \gamma_{X, Y} = \gamma'_{X, Y} \circ (\theta_X \otimes 1_Y) $$ {#eq:mlch-モジュールモーフィズム}
すべてのオブジェクト $X$ および $Y$。モジュールエンド関手のカテゴリは $\mathcal{E}(\mathcal{C})$ です。
:::

@fig:mlch-module-functor は 2 つのルールを示しています。 1 つ目は、$Y$ と $Z$ を $F$ に取り込む 2 つの方法を比較しており、五角形のような 5 つの矢印があります。 「モジュール」という言葉は代数に由来しており、正しいモジュールのマップ $f$ は $f(xy) = f(x) y$ を満たします。 2 つの射の合成は、両方とも @eq:mlch-module-morphism による射なので、$\mathcal{E}(\mathcal{C})$ はカテゴリです。

::: figure fig:mlch-module-functor {fig=f14-mlch-module-functor width=0.95}
$\gamma$ の 2 つのルール。$F(X)$ の場合は $FX$、$X \otimes Y$ の場合は $XY$ と書かれます。左: $((FX) Y) Z$ から $F(X(YZ))$ への 2 つの方法。上の方法では、$Y$、次に $Z$ を取り込み、括弧を $F$ 内に移動します。下の方法はブラケットを先に動かし、$YZ$を一気に取り込みます。右：$F$内でのユニットの取り込みと取り外しは、外側での取り外しと同じです。
:::

主な例は、オブジェクト $A$ と $\gamma_{X, Y} = \alpha_{A, X, Y}$ の $F = A \otimes -$ です。 @sec:mlch-strictification がルールをチェックします。

F6 (@def:fnt-functor-category) の関手 カテゴリは小さなカテゴリから始まるため、2 つの関手間の自然な変換がセットを形成します。ここで、$\mathcal{C}$ は大きくなる可能性があります。これは問題にはなりません。@eq:mlch-equivariant を持つ写像 $f$ は $f(1)$ によって固定されるため、射は $\mathcal{C}$ の 1 つの射によって固定されます。

::: lemma lem:mlch-value (単位での値)
$\theta \colon (F, \gamma) \to (F', \gamma')$ を $\mathcal{E}(\mathcal{C})$ の射とする。次に、オブジェクトごとに $Y$
$$ \theta_Y \circ F(\lambda_Y) \circ \gamma_{I, Y} = F'(\lambda_Y) \circ \gamma'_{I, Y} \circ (\theta_I \otimes 1_Y) . $$ {#eq:mlch-value}
したがって、$I$ で同じ値を持つ $(F, \gamma)$ から $(F', \gamma')$ までの 2 つの射は等しいです。 $\mathcal{C}$ が局所的に小さい場合、$\mathcal{E}(\mathcal{C})$ も局所的に小さいです。
:::

::: proof
$\lambda_Y \colon I \otimes Y \to Y$ に対する $\theta$ の自然性は $\theta_Y \circ F(\lambda_Y) = F'(\lambda_Y) \circ \theta_{I \otimes Y}$ となります。 $\gamma_{I, Y}$ で構成し、$X = I$ には @eq:mlch-module-morphism を使用します。 @eq:mlch-valueです。マップ $F(\lambda_Y)$ と $\gamma_{I, Y}$ は同型であるため、$\theta_I$ は $\theta_Y$ を決定します。射 $(F, \gamma) \to (F', \gamma')$ から集合 $\mathcal{C}(F(I), F'(I))$ への写像 $\theta \mapsto \theta_I$ は単射的になります。
:::

## 合成は厳密なテンソル積です

::: proposition prop:mlch-endofunctors-strict (モジュールエンドファンクタは厳密なモノイドカテゴリを形成します)
$\mathcal{C}$ をモノイダル圏とする。モジュールエンド関手 $(F, \gamma)$ および $(G, \delta)$ の場合、
$$ (F, \gamma) \otimes (G, \delta) = (F \circ G, \varepsilon) , \qquad \varepsilon_{X, Y} = F(\delta_{X, Y}) \circ \gamma_{G(X), Y} , $$ {#eq:mlch-モジュール-製品}
そして射 $\theta \colon (F, \gamma) \to (F', \gamma')$ と $\kappa \colon (G, \delta) \to (G', \delta')$ の場合は $(\theta \otimes \kappa)_X = F'(\kappa_X) \circ \theta_{G(X)}$ とします。恒等関数と単位オブジェクトとしての $\gamma = 1$ を使用すると、$\mathcal{E}(\mathcal{C})$ は厳密なモノイド カテゴリになります。
:::

::: proof
*オブジェクトの積。* マップ $\varepsilon_{X, Y} \colon F(G(X)) \otimes Y \to F(G(X) \otimes Y) \to F(G(X \otimes Y))$ は自然な同型写像です。 $\delta_{X, Y}$ に対する $\gamma$ の自然性は $\gamma_{G(X \otimes Y), Z} \circ (F(\delta_{X, Y}) \otimes 1) = F(\delta_{X, Y} \otimes 1) \circ \gamma_{G(X) \otimes Y, Z}$ となります。それで
$$ \begin{aligned} FG(\alpha) \circ \varepsilon_{X \otimes Y, Z} \circ (\varepsilon_{X, Y} \otimes 1) &= F\bigl( G(\alpha) \circ \delta_{X \otimes Y, Z} \circ (\delta_{X, Y} \otimes 1) \bigr) \circ \gamma_{G(X) \otimes Y, Z} \circ (\gamma_{G(X), Y} \otimes 1) \\ &= F(\delta_{X, Y \otimes Z}) \circ F(\alpha_{G(X), Y, Z}) \circ \gamma_{G(X) \otimes Y, Z} \circ (\gamma_{G(X), Y} \otimes 1) \\ &= F(\delta_{X, Y \otimes Z}) \circ \gamma_{G(X), Y \otimes Z} \circ \alpha_{FG(X), Y, Z} = \varepsilon_{X, Y \otimes Z} \circ \alpha_{FG(X), Y, Z} . \end{aligned} $$
2 番目のステップは、$(G, \delta)$ に対する @eq:mlch-module-pentagon で、3 番目のステップは、オブジェクト $G(X)$、$Y$、および $Z$ での $(F, \gamma)$ に対する同じルールです。ユニットは、$G$用と$F$用の@eq:mlch-module-unitによる$FG(\rho_X) \circ F(\delta_{X, I}) \circ \gamma_{G(X), I} = F(\rho_{G(X)}) \circ \gamma_{G(X), I} = \rho_{FG(X)}$です。

*射の積。* 変換 $\theta \otimes \kappa$ は、@def:fnt-horizontal の水平合成です。 @eq:mlch-module-morphism を満たします。
$$ \begin{aligned} F'(\kappa_{X \otimes Y}) \circ \theta_{G(X \otimes Y)} \circ F(\delta_{X, Y}) \circ \gamma_{G(X), Y} &= F'(\kappa_{X \otimes Y} \circ \delta_{X, Y}) \circ \theta_{G(X) \otimes Y} \circ \gamma_{G(X), Y} \\ &= F'(\delta'_{X, Y}) \circ F'(\kappa_X \otimes 1) \circ \gamma'_{G(X), Y} \circ (\theta_{G(X)} \otimes 1) \\ &= F'(\delta'_{X, Y}) \circ \gamma'_{G'(X), Y} \circ \bigl( (F'(\kappa_X) \circ \theta_{G(X)}) \otimes 1 \bigr) . \end{aligned} $$
この手順では、$\delta_{X, Y}$ に対して $\theta$ の自然性を使用し、次に $\kappa$ と $\theta$ に対して @eq:mlch-module-morphism を使用し、次に $\kappa_X$ に対して $\gamma'$ の自然性を使用します。 $\otimes$ が関手であることは、@thm:fnt-interchange の交換則です。

*厳密性* 関手の構成は単位としての単位関手と結合しており、変換の水平構成も同様です。 3 番目のペア $(H, \zeta)$ の場合、三重積を形成する両方の方法で $F(G(\zeta_{X, Y})) \circ F(\delta_{H(X), Y}) \circ \gamma_{GH(X), Y}$ が得られます。したがって、$\mathcal{E}(\mathcal{C})$ の積は厳密に結合し、単位オブジェクトは厳密な単位になります。
:::

カテゴリ $\mathcal{E}(\mathcal{C})$ は、$\mathcal{C}$ が何であっても厳密です。 $\mathcal{C}$ のアソシエーターは失われません。オブジェクトのデータ $\gamma$ に移動しました。

::: check chk:mlch-cayley
1. $\{0, 1\}$ 上の文字列のモノイドで、$f$ が $f(xy) = f(x) y$ を満たすマップはどれですか?
2. $F = A \otimes -$ と $\gamma = \alpha$ に対して、@eq:mlch-module-pentagon はモノイダル圏のどの公理になりますか?
3. $\mathcal{C}$ を厳密にし、$F = A \otimes -$ を $\gamma = 1$ とします。 $\mathcal{E}(\mathcal{C})$における$A \otimes -$と$B \otimes -$の積は何ですか?
:::
