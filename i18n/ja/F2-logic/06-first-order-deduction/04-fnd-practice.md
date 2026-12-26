---
title: 実用的な導出
---

@sec:pnd-and-implies のように、ボトムアップからの導出の検索は量化子にまで及びます。 $\forall x \, \varphi$ を導出するには、$x$ が自由であるオープン仮定なしで $\varphi$ を導出します。必要に応じて、最初に $x$ の名前を変更します。 $\exists x \, \varphi$ を導出するには、証人 $t$ を見つけて、$\varphi[t/x]$ を導出します。仮定 $\exists x \, \varphi$ は、残りの導出でその証人が利用できるように、${\exists}\mathrm{E}$ によって早期に使用するのが最適です。仮定 $\forall x \, \varphi$ は、目標に必要な条件を使用して ${\forall}\mathrm{E}$ によって後で使用されます。

## 否定の法則

F1 は、数量詞の前の否定の法則を数量詞 (@prop:negate-forall、@prop:negate-exists) の意味によって証明しました。ここでは導出可能な式を示します。

::: proposition prop:fnd-quantifier-negation (量指定子の否定)
各式 $\varphi$ と各変数 $x$ について:

1. $\neg \forall x \, \varphi \vdash \exists x \, \neg \varphi$;
2. $\exists x \, \neg \varphi \vdash \neg \forall x \, \varphi$;
3. $\neg \exists x \, \varphi \vdash \forall x \, \neg \varphi$;
4. $\forall x \, \neg \varphi \vdash \neg \exists x \, \varphi$。

パート 2、3、および 4 には、RAA を使用しない派生があります。
:::

::: proof
パート 3 では、ラベル 1 を持つ $\varphi$ を仮定します。次に、$x$ という用語を持つ ${\exists}\mathrm{I}$ は $\exists x \, \varphi$ を与えますが、これは $\neg \exists x \, \varphi$ と矛盾します。
$$ \dfrac{\dfrac{\dfrac{\neg \exists x \, \varphi \qquad \dfrac{[\varphi]^1}{\exists x \, \varphi}\ {\exists}\mathrm{I}}{\bot}\ {\to}\mathrm{E}}{\neg \varphi}\ {\to}\mathrm{I}^1}{\forall x \, \neg \varphi}\ {\forall}\mathrm{I} $$
${\forall}\mathrm{I}$ では、開いた仮定は $\neg \exists x \, \varphi$ であり、その中に $x$ がバインドされています。パート 1 では、RAA で同じアイデアを 2 回使用しています。ラベル 2 の $\neg \exists x \, \neg \varphi$ を仮定し、ラベル 1 の仮定 $\neg \varphi$ から RAA によって $\varphi$ を導出します。
$$ \dfrac{\dfrac{\neg \forall x \, \varphi \qquad \dfrac{\dfrac{\dfrac{[\neg \exists x \, \neg \varphi]^2 \qquad \dfrac{[\neg \varphi]^1}{\exists x \, \neg \varphi}\ {\exists}\mathrm{I}}{\bot}\ {\to}\mathrm{E}}{\varphi}\ \mathrm{RAA}^1}{\forall x \, \varphi}\ {\forall}\mathrm{I}}{\bot}\ {\to}\mathrm{E}}{\exists x \, \neg \varphi}\ \mathrm{RAA}^2 $$
${\forall}\mathrm{I}$ では、前提の開いた仮定は $\neg \exists x \, \neg \varphi$ であり、後で $\mathrm{RAA}^2$ によって解除されますが、$\mathrm{RAA}^1$ が $\neg \varphi$ を解除したため、他には何もありません。変数 $x$ は $\neg \exists x \, \neg \varphi$ にバインドされています。パート 2 と 4 は @exr:fnd-negation-laws です。
:::

::: lean prop:fnd-quantifier-negation
:::

## 数量詞の交換

::: proposition prop:fnd-exchange (数量詞の交換)
各式 $\varphi$ とすべての変数 $x$、$y$、$\exists x \, \forall y \, \varphi \vdash \forall y \, \exists x \, \varphi$。
:::

::: proof
固有変数 $x$ を使用した ${\exists}\mathrm{E}$ によって、仮定を早期に使用します。
$$ \dfrac{\dfrac{\exists x \, \forall y \, \varphi \qquad \dfrac{\dfrac{[\forall y \, \varphi]^1}{\varphi}\ {\forall}\mathrm{E}}{\exists x \, \varphi}\ {\exists}\mathrm{I}}{\exists x \, \varphi}\ {\exists}\mathrm{E}^1}{\forall y \, \exists x \, \varphi} \ {\forall}\mathrm{I} $$
ステップ ${\forall}\mathrm{E}$ および ${\exists}\mathrm{I}$ では、用語 $y$ および $x$ が使用されます。 ${\exists}\mathrm{E}$ では、$x$ は結論 $\exists x \, \varphi$ に拘束され、マイナー導出には他に未解決の仮定がありません。 ${\forall}\mathrm{I}$ では、$y$ はオープン仮定 $\exists x \, \forall y \, \varphi$ にバインドされています。
:::

::: lean prop:fnd-exchange
:::

逆の $\forall y \, \exists x \, \varphi \vdash \exists x \, \forall y \, \varphi$ は、$\varphi = R(x, y)$ に対しては失敗します。導出してみてください。仮定から、${\forall}\mathrm{E}$ と $y$ は $\exists x \, R(x, y)$ を与え、${\exists}\mathrm{E}$ は仮定 $R(x, y)$ を与えます。 $\forall y \, R(x, y)$ に到達するには、$y$ 上のステップ ${\forall}\mathrm{I}$ には、$y$ がフリーではなく、$R(x, y)$ がフリーではないという前提が必要になります。証人 $x$ は $y$ に依存します。検索の失敗は何も証明しませんが、@fig:fnd-exchange の構造は証明します。@sec:fnd-soundness の健全性定理により、導出は存在しません。

::: figure fig:fnd-exchange {fig=f2-fnd-exchange width=0.8}
2 つの要素 $a$ および $b$ を含む構造。$R$ は等価です。各要素にはそれ自体への矢印があり、他の要素への矢印はありません。各 $y$ には $R(x, y)$ を伴う $x$、つまり $x = y$ があるため、$\forall y \, \exists x \, R(x, y)$ は true になります。いいえ、$x$ は $y$ の両方の値に対して $R(x, y)$ を持っているため、$\exists x \, \forall y \, R(x, y)$ は false になります。
:::

## 酒飲みの公式

::: proposition prop:fnd-drinker (酒飲みの公式)
各単項関係記号 $D$、$\vdash \exists x \, (D(x) \to \forall y \, D(y))$。
:::

バーにいる人々を宇宙として、$D(x)$ を「$x$ ドリンク」と読みます。公式によれば、「この人が酒を飲めば、みんなも酒を飲む」という人がいる。それは間違っているように思えますが、それは有効であり、導出によってその理由がわかります。

::: proof
中間の除外 (@prop:pnd-excluded-middle)、$\vdash \forall y \, D(y) \vee \neg \forall y \, D(y)$、および ${\vee}\mathrm{E}$ により、証明は @fig:fnd-drinker の 2 つの場合に分割されます。 $\forall y \, D(y)$ が成立する場合、各人が証人になります。${\to}\mathrm{I}$ は無罪放免で $D(x) \to \forall y \, D(y)$ を与え、${\exists}\mathrm{I}$ は $x$ という用語を使用します。 $\neg \forall y \, D(y)$ が成り立つ場合、@prop:fnd-quantifier-negation のパート 1 は $\exists y \, \neg D(y)$ を与え、${\exists}\mathrm{E}$ は飲酒をしない人 $y$ を取得します。この $y$ では、$D(y)$ の仮定により $\bot$ が得られ、その後 ${\bot}\mathrm{E}$ により $\forall y \, D(y)$ が得られるため、${\to}\mathrm{I}$ から $D(y) \to \forall y \, D(y)$ が得られ、${\exists}\mathrm{I}$ では $y$ という用語が使用されます。 ${\exists}\mathrm{E}$ では、$y$ が結論に拘束され、マイナー導出に関する他の唯一の未解決の仮定は ${\to}\mathrm{I}$ によって解消されます。
:::

::: lean prop:fnd-drinker
:::

::: figure fig:fnd-drinker {fig=f2-fnd-drinker width=0.95}
酒飲み派生の2件。左: 全員が飲む場合は、$x$ を飲みます。右: 誰もが酒を飲まない場合は、酒を飲まない $y$ を連れて行きます。この場合、$D(y)$ は false となり、その意味が当てはまります。 (1) とマークされた手順は、@prop:fnd-quantifier-negation のパート 1 です。以下の ${\vee}\mathrm{E}$ ステップでは、$\forall y \, D(y)$ の中間が除外され、2 つのツリーが結合されます。
:::

派生では飲酒者の名前は示されていません。証人は、一方の事件では $x$ であり、もう一方の事件では $y$ ですが、どちらの事件が当てはまるかはわかりません。この証明では、@prop:fnd-quantifier-negation の除外された中間部の内側とパート 1 の内側で RAA を 2 回使用しており、@exr:fnd-drinker-intuitionistic は、RAA なしでは導出ができないことを示しています。宇宙は空ではないので、最初のケースには取得する要素があります。

## 群の公理からの導出

導出では公理を未解決の仮定として使用する場合があります。二項関数記号と定数記号、および群の公理を備えた言語 $\{\cdot, e\}$ を考えてみましょう。

- (G1) $\forall x \, \forall y \, \forall z \, ((x \cdot y) \cdot z = x \cdot (y \cdot z))$;
- (G2) $\forall x \, (x \cdot e = x \wedge e \cdot x = x)$;
- (G3) $\forall x \, \exists y \, (x \cdot y = e \wedge y \cdot x = e)$。

::: proposition prop:fnd-group-identity (アイデンティティはユニークです)
$\mathrm{G2} \vdash \forall y \, (\forall x \, (y \cdot x = x) \to y = e)$。
:::

::: proof
F1 では、証明は $y = y \cdot e = e$ という 1 行です。派生として:
$$ \dfrac{\dfrac{\dfrac{\dfrac{\dfrac{\mathrm{G2}}{y \cdot e = y \wedge e \cdot y = y}\ {\forall}\mathrm{E}}{y \cdot e = y}\ {\wedge}\mathrm{E} \qquad \dfrac{[\forall x \, (y \cdot x = x)]^1}{y \cdot e = e}\ {\forall}\mathrm{E}}{y = e}\ {=}\mathrm{E}}{\forall x \, (y \cdot x = x) \to y = e}\ {\to}\mathrm{I}^1}{\forall y \, (\forall x \, (y \cdot x = x) \to y = e)}\ {\forall}\mathrm{I} $$
${\forall}\mathrm{E}$ の 2 つのステップでは、$y$ および $e$ という用語が使用されます。ステップ ${=}\mathrm{E}$ には、$t = y \cdot e$、$u = y$、および $\varphi$、式 $x = e$ があるため、$\varphi[t/x]$ は $y \cdot e = e$、$\varphi[u/x]$ は $y = e$ になります。 ${\forall}\mathrm{I}$ では、開いた仮定は文 G2 です。
:::

::: lean prop:fnd-group-identity
:::

導出では G2 のみを使用し、G2 の $x \cdot e = x$ 部分のみを使用します。導出は、証明に必要な公理を正確に示します。 @exr:fnd-inverse-unique は、逆行列が一意であるのと同じ方法で導出されます。

## 名前の変更

バインドされた変数の名前は重要ではなく、ルールでそれを示すことができます。

::: proposition prop:fnd-renaming (バインドされた変数の名前変更)
$y$ を $\varphi$ には出現しない変数とする。次に、$\forall x \, \varphi \vdash \forall y \, \varphi[y/x]$ と $\forall y \, \varphi[y/x] \vdash \forall x \, \varphi$、$\exists$ についても同様です。
:::

たとえば、$y$ という用語を使用した ${\forall}\mathrm{E}$ による $\forall x \, P(x) \vdash \forall y \, P(y)$ と、$y$ 上の ${\forall}\mathrm{I}$ です。一般的なケースの証明は @exr:fnd-renaming です。 @prop:fnd-renaming および @prop:pnd-move-assumption では、バインドされた変数の名前を数式内で変更できるため、${\forall}\mathrm{E}$、${\exists}\mathrm{I}$、および ${=}\mathrm{E}$ の「置換可能」条件にはコストはかかりません。最初に名前を変更してから置換します。

::: check chk:fnd-practice
1. $\forall x \, \forall y \, R(x, y) \vdash \forall x \, R(x, x)$ と $\exists x \, R(x, x) \vdash \exists x \, \exists y \, R(x, y)$ を導出します。
2. @prop:fnd-quantifier-negation のパート 1 の導出では、$[\neg \varphi]^1$ には $x$ が空いていると仮定します。ステップ ${\forall}\mathrm{I}$ が条件を満たすのはなぜですか?
3. G2 が $\forall x \, (x \cdot e = x)$ に置き換えられた場合、@prop:fnd-group-identity の導出のどの公理とどのステップが変更されますか?
:::
