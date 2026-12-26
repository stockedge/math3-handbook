---
title: 有界数式
---

最後のセクションのテストでは、「$x \subseteq y$」または「$f$ は $A$ の選択関数です」が $M$ と $\mathbf{V}$ で同じ意味であることが必要でした。ここで、特定の形式のすべての式について 1 回証明します。

::: definition def:absm-absolute (絶対式)
$M \subseteq N$ をクラスとします。すべての $a_1, \dots, a_n \in M$ について、式 $\varphi(x_1, \dots, x_n)$ は、$M, N$ の **絶対式** です。
$$ \varphi^M(a_1, \dots, a_n) \iff \varphi^N(a_1, \dots, a_n) . $$
$M$ から $N$ への含意のみが成立する場合、$\varphi$ は *上方絶対* です。 $N$ から $M$ までの 1 つだけが成立する場合、それは *下方絶対* です。 $N = \mathbf{V}$ の場合は、「$M$ の絶対」と言います。

$F$ を、式 $\psi(\bar{x}, y)$ で与えられるクラス関数とします。 $F$ のドメイン内のすべての $\bar{a} \in M$ に対して $F(\bar{a}) \in M$ があり、$M$ に対して $\psi$ が絶対である場合、$F$ は $M$ に対して *絶対* です。
:::

「$M$の絶対値」は、F3(@def:cum-reflects)の「$M$が$\varphi$を反映する」と同じです。

## 境界のある量化子

::: definition def:absm-delta-zero ($\Delta_0$ 式)
集合論の **$\Delta_0$ 式**、または *有界* 式は、これらの規則に従って構築されます。

1. 原子式 $x \in y$ および $x = y$ は $\Delta_0$ です。
2. $\varphi$ および $\psi$ が $\Delta_0$ である場合、$\neg \varphi$、$\varphi \wedge \psi$、$\varphi \vee \psi$、$\varphi \to \psi$、および $\varphi \leftrightarrow \psi$ も同様です。
3. $\varphi$ が $\Delta_0$ と $x$、$y$ が異なる変数の場合、$\exists x\, (x \in y \wedge \varphi)$ と $\forall x\, (x \in y \to \varphi)$ は $\Delta_0$ になります。 $\exists x \in y\ \varphi$ および $\forall x \in y\ \varphi$ と書きます。
:::

F2 は算術に対して同じ概念を持ち、$x < y$ を境界 (@def:pa-delta-zero) とします。

::: theorem thm:absm-delta-zero ($\Delta_0$ 式は絶対値です)
$M$ を推移クラス、$\varphi$ を $\Delta_0$ 式とします。したがって、$M$ に対して $\varphi$ は絶対です。
:::

これはスキーマであり、$\varphi$ ごとに 1 つの定理です。その証明では集合に関する公理は使用されません。

::: proof
$\varphi$ では誘導を使用します。原子式はその相対化に等しい。 $\varphi$ と $\psi$ が $M$ に対して絶対である場合、相対化によって接続詞が保持されるため、$\neg \varphi$、$\varphi \wedge \psi$、およびその他の組み合わせも絶対になります。

$\varphi(y, \bar{z})$ を $\exists x \in y\ \psi(x, y, \bar{z})$ とし、$b, \bar{c} \in M$ とします。次に、$\varphi^M(b, \bar{c})$ は次のように言います。$a \in b$ と $\psi^M(a, b, \bar{c})$ を含む $a \in M$ があります。 $M$ は推移的であり、$b \in M$ であるため、各 $a \in b$ は $M$ 内にあります。したがって、「$a \in M$」は省略してもよいでしょう。 $\psi$ の仮説により、$\psi^M(a, b, \bar{c})$ を $\psi(a, b, \bar{c})$ に置き換えることができます。 $a \in b$ と $\psi(a, b, \bar{c})$ があり、これは $\varphi(b, \bar{c})$ であることがわかります。式 $\forall x \in y\ \psi$ は $\neg \exists x \in y\ \neg \psi$ です。
:::

@fig:absm-bounded に理由が表示されます。

::: figure fig:absm-bounded {fig=f9-absm-bounded width=0.8}
パラメータ $b = \{\{1\}, 2\}$ を使用した $\Delta_0$ 式で何がわかるか。最初の有界量化子は $b$ の要素上で実行され、次の有界量化子はその要素上で実行されます。これらのセットはすべて、破線のフレームである $\operatorname{TC}(b)$ 内にあります。 $b$ を含む推移クラスには、それらがすべて含まれます。中空の点は他のセットであり、公式では決して問われません。
:::

$\varphi(b)$ の真実は、$b$ と $\operatorname{TC}(b)$ のセットにのみ依存します。

## 絶対概念のリスト

::: proposition prop:absm-basic-notions (基本的な絶対概念)
これらの概念は、ZF の $\Delta_0$ 式で定義できます。したがって、それらは各推移的クラス $M$ に対して絶対的です。

1. $x \subseteq y$; $x = \emptyset$; $z = \{x, y\}$; $z = x \cup y$; $z = x \cap y$; $z = x \setminus y$; $z = \bigcup x$; $z = x \cup \{x\}$。
2. $z = (x, y)$; "$z$ は順序付きペアです"; $z = x \times y$。
3. "$r$ はリレーションです"; "$f$ は関数です"; $x \in \operatorname{dom} f$; $y \in \operatorname{ran} f$; $f(x) = y$; "$f$ は $x$ から $y$ への全単射です"; $g = f \restriction x$。
4. "$x$ は推移的です"; "$x$ は順序数です"; "$x$ は極限順序数です"; "$x$ は自然数です"; $x = \omega$。
:::

::: proof
それぞれの種類について 1 つの式を実行します。他の人も同じパターンに従います。

*方程式* $z = \bigcup x$ は、$\forall y \in x\ \forall u \in y\ (u \in z)$ と $\forall u \in z\ \exists y \in x\ (u \in y)$ という 2 つの包含を示します。また、$z = \{x, y\}$は$x \in z \wedge y \in z \wedge \forall u \in z\ (u = x \vee u = y)$です。

*順序ペア* 定義により、$(x, y) = \{\{x\}, \{x, y\}\}$。つまり、$z = (x, y)$ は
$$ \exists u \in z\ \exists v \in z\ \bigl( u = \{x\} \wedge v = \{x, y\} \wedge \forall w \in z\ (w = u \vee w = v) \bigr) , $$
ここで、$u = \{x\}$ および $v = \{x, y\}$ は、上記の $\Delta_0$ の式を表します。 「$z$ は順序付きペア」の場合、これらの量化子には制限がないため、$\exists x\, \exists y$ と書くことはできません。ただし、座標は $z$ の要素の要素です。したがって、$\exists u \in z\ \exists x \in u\ \exists v \in z\ \exists y \in v\ (z = (x, y))$と書きます。

*関係と関数* 「$r$ は関係」は $\forall p \in r\ (p \text{ is an ordered pair})$ です。 「$(x, y) \in f$で$y$あり」が$\exists p \in f\ \exists v \in p\ \exists y \in v\ (p = (x, y))$、こちらが$x \in \operatorname{dom} f$です。このようにして、$f$ のペアの座標上の各量化子は 3 つの境界を取得します。 「$f$ は関数です」は、$f$ が関係であり、同じ最初の座標を持つ $f$ 内の 2 つのペアが等しいことを示します。

*順序数* 「$x$ は推移的」は $\forall y \in x\ \forall z \in y\ (z \in x)$ です。基本的に、$x$ は、$x$ が推移的であり、$\forall y \in x\ \forall z \in x\ (y \in z \vee y = z \vee z \in y)$ である場合にのみ順序数です。実際、$\in$ は $x$ に基づいているため、$\in$ による線形順序は適切な順序です。順序数 $x$ は、空でない場合、および $\forall y \in x\ \exists z \in x\ (y \in z)$ の場合に制限されます。自然数は、$x$ も $x$ の要素も制限にならない順序数 $x$ です。最後に、$\omega$ は、要素として限界順序を持たない唯一の限界順序です。
:::

::: example ex:absm-ordered-pair (小さなセットで「オーダーペアです」)
$M = \{0, 1, 2, \{1\}, z\}$を$z = (0, 1) = \{\{0\}, \{0, 1\}\} = \{1, 2\}$にしましょう。集合 $M$ は推移的です。 「$z$ は順序ペア」という式は、$\exists u \in z$ で始まります。 $u = 1$と$x = 0 \in u$を採用します。この場合、$v = 2$ と $y = 1 \in v$、および $z = (0, 1)$ は true になります。つまり、$u = \{0\}$、$v = \{0, 1\}$、および $z$ には他の要素がありません。答えは、$z$ を含む各推移セットで同じです。セット $M' = \{0, z\}$ は推移的ではありません。 $M'$ には $u \in z$ が存在しないため、$M'$ は $z$ が空であることを示します。
:::

この命題は、$M$ に必要なセット $\{1, 2\} \notin \omega$ が含まれていることを示していません。 $M$ でペアリング、結合、分離が true の場合、$M$ は $\{x, y\}$、$(x, y)$、$x \cup y$、$\bigcup x$、$x \setminus y$、$\operatorname{dom} f$、および $\operatorname{ran} f$ の下で閉じられます。 $M$ での置換により、$x \times y$ の下でも閉じられます。最初に 1 つの $a \in x$ に対して $\{a\} \times y$ を形成し、次にこれらすべてのセット、次にその和集合を形成します。

## 制限のない 1 つの量化子

::: definition def:absm-sigma-one ($\Sigma_1$ と $\Pi_1$)
$\varphi$ を $\Delta_0$ 式とします。式 $\exists y_1 \dots \exists y_k\, \varphi$ は $\Sigma_1$ と呼ばれ、式 $\forall y_1 \dots \forall y_k\, \varphi$ は $\Pi_1$ と呼ばれます。 $T$ を理論としましょう。 $T$ が $\Sigma_1$ 式と同等であること、また $\Pi_1$ 式と同等であることを証明する場合、式は $\Delta_1$ *in* $T$ になります。
:::

::: corollary cor:absm-sigma-one ($\Sigma_1$ は上昇、$\Pi_1$ は下落)
$M$ を推移的なクラスとしましょう。

1. 各 $\Sigma_1$ 式は $M$ に対して上向きの絶対値であり、各 $\Pi_1$ 式は $M$ に対して下向きの絶対値です。
2. $\varphi$ が $T$ の $\Delta_1$ であり、$T$ の公理が $M$ と $\mathbf{V}$ で真である場合、$\varphi$ は $M$ にとって絶対です。
:::

::: proof
*パート 1.* $\varphi(\bar{y}, \bar{x})$ を $\Delta_0$ とします。 $\bar{a} \in M$ と一部の $\bar{b} \in M$ に $\varphi^M(\bar{b}, \bar{a})$ がある場合、@thm:absm-delta-zero による $\varphi(\bar{b}, \bar{a})$。したがって、$\exists \bar{y}\, \varphi(\bar{y}, \bar{a})$ は $\mathbf{V}$ で true になります。 $\Pi_1$ 式の否定は $\Sigma_1$ 式と同等であり、これによりもう一方の主張が得られます。

*パート 2.* $T$ が $\varphi \leftrightarrow \sigma$ と $\varphi \leftrightarrow \pi$ を、$\sigma$ と $\Sigma_1$ および $\pi$ と $\Pi_1$ の式で証明してみましょう。これらの同等性は、$M$ と $\mathbf{V}$ にも当てはまります。 $\varphi^M(\bar{a})$ の場合、$\sigma^M(\bar{a})$、つまりパート 1 による $\sigma(\bar{a})$、つまり $\varphi(\bar{a})$。 $\varphi(\bar{a})$ の場合は、$\pi(\bar{a})$、つまり $\pi^M(\bar{a})$、つまり $\varphi^M(\bar{a})$ となります。
:::

パート 2 には、2 つの証明に現れる $T$ の有限個の公理だけが必要です。 @fig:absm-hierarchyを参照してください。

::: figure fig:absm-hierarchy {fig=f9-absm-hierarchy width=0.85}
式の 4 つのクラスと、推移的クラス $M$ と $\mathbf{V}$ の間で真理が通過する方向。 $\Delta_0$ 式は絶対です。 $M$ の証人は $\mathbf{V}$ の証人であるため、$\Sigma_1$ の式は上がります。 $\Pi_1$ 式はダウンします。 $\Delta_1$ の公式は、理論 $T$ のモデルの両方を実行します。
:::

たとえば、「$x$ は数えられます」は、$\Sigma_1$ 式 $\exists f\ (f \text{ is a one-to-one function from } x \text{ into } \omega)$ です。ここで、$\omega$ には、$w = \omega$ を含む 2 番目の量化子 $\exists w$ が必要です。モデル $M$ が $x$ が可算であると言っている場合、$x$ は可算です。セクション 1.7 に示すように、その逆は失敗します。 「$R$ は $A$ で十分に根拠がある」は $\Pi_1$ 式です。$A$ の空ではないサブセットである各 $X$ には、$R$ 最小要素があります。セクション 1.5 では、ZF でも $\Sigma_1$ であることが示されています。

## 変化する概念

::: example ex:absm-not-absolute (絶対ではない3つの概念)
$M$ を順序数 $\omega + 2 = \{0, 1, 2, \dots, \omega, \omega + 1\}$ とします。これは推移的な集合であり、その要素は順序数です。

1. *「$x$ は基数です。」* これは、$x$ が順序数であり、$x$ の要素を $x$ にマップする関数がないことを示しています。 $M$ の空でない各要素には $0$ が含まれており、ペアの要素 $\{a\}$ と $\{a, b\}$ は両方とも空ではないため、$M$ の要素は順序付きペアではありません。したがって、$M$ には $\emptyset$ 以外の機能はありません。 $\omega + 1$ は枢機卿であると書かれていますが、$\mathbf{V}$ ではこれは誤りです。
2. *「$x$ は数えられません。」* 同じ理由で、$M$ は $\omega + 1$ は数えられないと言います。 $\mathbf{V}$ では可算です。
3. *「$y$ は $x$ の冪集合です。」* $2$ のサブセットは、$0$、$1$、$\{1\}$、および $2$ です。 $M$には$0$、$1$、$2$しかありません。したがって、$M$ は、$3 = \{0, 1, 2\}$ が $2$ の冪集合であることを示します。一般に、$M$ は、$n + 1$ が $n$ の冪集合であると言います。
:::

3 つはすべて $\Pi_1$ 概念です。「関数ごとに」または「サブセットごとに」で始まります。小規模なモデルでは関数とサブセットが欠落しているため、反例がないためにそのようなステートメントを信じることができます。モデル $\omega + 2$ はいくつかの公理を満たします。しかし、セクション 1.7 が示すように、多くの公理の可算推移モデルは同じ間違いを犯します。

::: pitfall
「$x$ は有限」は「$x$ は可算」のように見えますが、べき乗集合公理のない ZF の推移モデルでは絶対的です。 $x \in M$ が有限の場合、ある $n \in \omega$ から $x$ への全単射は $M$ の有限サブセットであり、$M$ にはペアリングとユニオンによるその有限サブセットが含まれます。したがって、「有限」は上昇するだけでなく下降します。
:::

::: check chk:absm-delta-zero
1. 「$z = x \cap y$」と「$x$はシングルトン」を$\Delta_0$の式として書きます。
2. 「$x$ と $y$ は同数」は、$\Sigma_1$、$\Pi_1$、あるいは両方ですか?どの方向が絶対的なのでしょうか？
3. $M \subseteq N$ を推移クラスとし、$\alpha \in M$ を $N$ の基数とします。 $\alpha$ は $M$ の枢機卿ですか?
:::
