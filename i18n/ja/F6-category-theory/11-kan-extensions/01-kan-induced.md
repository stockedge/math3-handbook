---
title: 誘導された G セット
---

このセクションでは、サブグループに対する $G$ セットの制限の左および右の随伴を構築します。これらは Kan 拡張の最初の例です。

## サブグループへの制限

$G$ をグループとします。 $G$セットは、$G$(@def:act-action)の左アクションのセットです。 @prop:fnt-actions により、$G$ セットは関手 $\mathsf{B}G \to \mathsf{Set}$ であり、等変マップは自然変換であるため、$G$ セットは関手 カテゴリ $[\mathsf{B}G, \mathsf{Set}]$ を形成します。等変写像のセットについては $\operatorname{Hom}_G(Y, Y')$ と書きます。

$H$ を $G$ のサブグループとする。 $G$ に $H$ を含めることは関手 $i \colon \mathsf{B}H \to \mathsf{B}G$ です。 $i$との合成は関手です
$$ i^\ast \colon [\mathsf{B}G, \mathsf{Set}] \to [\mathsf{B}H, \mathsf{Set}] , \qquad i^\ast Y = Y \circ i . $$
$G$ セット $Y$ を同じセットに送信し、$H$ の要素のみが作用し、等変マップを維持します。 $i^\ast Y$ を $Y$ から $H$ への制限と呼び、その 2 つの随伴を探します。

## 誘導された G セットと共誘導された G セット

左随伴は、最も自由な方法で $H$ セット $X$ から $G$ セットを作成する必要があります。 $G$ の要素ごとに $X$ のコピーを 1 つ取り、そのコピーを $H$ のアクションに沿って貼り付けます。

$X$ を $H$ セットとします。 $G \times X$ 上で、$\sim$ を次によって生成された同値関係とします。
$$ (g h, x) \sim (g, h \cdot x) \qquad \text{for } g \in G, \ h \in H, \ x \in X . $$ {#eq:kan 誘発}
誘導された $G$ セット $G \times_H X$ は、アクション $g' \cdot [g, x] = [g' g, x]$ を持つクラス $[g, x]$ のセットです。左側の $g'$ による乗算により、@eq:kan-induced の 2 つの辺が $(g' g h, x)$ および $(g' g, h \cdot x)$ に送信され、これらも再び関連するため、このアクションは明確に定義されています。

共誘導された $G$ セットはマップのセットです
$$ \operatorname{Hom}_H(G, X) = \{ \varphi \colon G \to X : \varphi(h g) = h \cdot \varphi(g) \text{ for all } h \in H, \ g \in G \} , $$
アクション $(g' \cdot \varphi)(g) = \varphi(g g')$ で。マップ $g' \cdot \varphi$ は、$(g' \cdot \varphi)(h g) = \varphi(h g g') = h \cdot (g' \cdot \varphi)(g)$ 以来、再びセットに含まれています。 $(g_1 \cdot (g_2 \cdot \varphi))(g) = \varphi(g g_1 g_2) = ((g_1 g_2) \cdot \varphi)(g)$ 以降、ルールは左アクションです。

::: theorem thm:kan-induced (Induced and coinduced G-sets) {lean="none: Mathlib has induced and coinduced linear representations but not induced and coinduced G-sets, and building the quotient set with its action, the coinduced set and the two natural bijections is long"}
$H$ をグループ $G$ のサブグループとする。各 $H$ セット $X$ および各 $G$ セット $Y$ には全単射があります
$$ \operatorname{Hom}_G(G \times_H X, Y) \cong \operatorname{Hom}_H(X, i^\ast Y) , \qquad \operatorname{Hom}_H(i^\ast Y, X) \cong \operatorname{Hom}_G(Y, \operatorname{Hom}_H(G, X)) , $$ {#eq:カン・フロベニウス}
$X$ と $Y$ では自然です。したがって、$G \times_H -$ は $i^\ast$ に左結合し、$\operatorname{Hom}_H(G, -)$ は $i^\ast$ に右結合します。
:::

::: proof
最初の全単射は、等変マップ $f \colon G \times_H X \to Y$ を $u(x) = f([e, x])$ に送信します。マップ $u$ は、$f([e, h \cdot x]) = f([h, x]) = h \cdot f([e, x])$ 以降、$H$ と等価です。逆に、$u$ をマップ $f([g, x]) = g \cdot u(x)$ に送信します。このマップは $g h \cdot u(x) = g \cdot u(h \cdot x)$ 以来明確に定義されており、$G$ と同等です。

2 番目の全単射は、$H$ と等価なマップ $u \colon Y \to X$ を $f(y)(g) = u(g \cdot y)$ を含むマップ $f$ に送信します。ここでは $f(y)(h g) = h \cdot f(y)(g)$ なので、$f(y)$ は $\operatorname{Hom}_H(G, X)$ の中にあります。また、$f(g' \cdot y)(g) = u(g g' \cdot y) = (g' \cdot f(y))(g)$なので、$f$は等価です。逆に、$f$ をマップ $y \mapsto f(y)(e)$ に送信します。どちらの全単射も合成によってマップに作用するため、$X$ と $Y$ では自然です。
:::

@thm:kan-induced の付加は、フロベニウスの返報性の一種です。線形表現の場合、$H$ から $G$ への誘導は制限に隣接したままになり、これにより文字の相反則が得られます。

## 数える

::: proposition prop:kan-counts (Sizes of induced and coinduced G-sets) {lean="none: the sets it counts are the induced and coinduced G-sets of the theorem before it, which have no Lean form yet"}
$G$ を有限グループ、$H$ をインデックス $[G : H]$ (@def:cos-index) のサブグループ、$X$ を有限 $H$ セットとします。それから
$$ |G \times_H X| = [G : H] \, |X| , \qquad |\operatorname{Hom}_H(G, X)| = |X|^{[G : H]} . $$ {#eq:kan-counts}
:::

::: proof
2 番目のカウントを証明し、@exr:kan-induced-orbits が最初のカウントを示します。 $n = [G : H]$ とし、各右剰余類 $H g_j$ の 1 つの要素 $g_j$ を選択します。 $\operatorname{Hom}_H(G, X)$ のマップ $\varphi$ は、$\varphi(h g_j) = h \cdot \varphi(g_j)$ 以降、その $n$ 値 $\varphi(g_j)$ によって固定されます。逆に、$n$ の各値 $x_j$ を選択すると、$\varphi(h g_j) = h \cdot x_j$ によってそのようなマップが得られます。これは、$G$ の各要素が、ちょうど 1 つのペア $(h, j)$ に対して $h g_j$ であるためです。
:::

@fig:kan-induced は、$S_3$ のインスタンスを示します。ここで、$X$ は、$s^k \mapsto s^k \cdot 0$ によってそれ自身に作用する $H$ です。したがって、$G \times_H X$ は、$[g, h] \mapsto g h$ によって、それ自体で動作する $G$ です。

さらに 3 つの事例が建設の範囲を示しています。

1. ※ワンポイント※ $H$集合$X = \{\ast\}$の場合、クラス$[g, \ast]$は剰余類$g H$なので、$G \times_H \{\ast\}$は左剰余類の$G$集合$G / H$となります。
2. *自明な部分群。* $H = \{e\}$ の場合、関係 @eq:kan-induced は等価なので、$G \times_{\{e\}} X = G \times X$ となり、$G$ は最初の因子に作用します。これは、$X$ セットの無料 $G$ セットです。
3. *グループ全体* $H = G$ の場合、写像 $[g, x] \mapsto g \cdot x$ は同型 $G \times_G X \cong X$ であり、$i^\ast = 1$ の両方の随伴が恒等式です。

@sec:kan-definition は任意の関手を持つ合成の随伴を定義し、@sec:kan-pointwise は再び @eq:kan-induced をコリミットとして見つけます。

::: check chk:kan-induced
1. $G = \mathbb{Z}/4$ と $H = \{0, 2\}$ とし、$2$ を $X = \{0, 1\}$ でスワップとして機能させます。 $G \times_H X$ にはいくつの要素といくつの軌道がありますか?
2. $X$ と $X'$ を $H$ セットとします。 $G \times_H (X \sqcup X')$ が $G$ 集合として $(G \times_H X) \sqcup (G \times_H X')$ と同型であることを示します。
3. $H = \{e\}$ については、$\operatorname{Hom}_H(G, X)$ がすべてのマップ $G \to X$ の集合であることを示し、$|G| = 3$ と $|X| = 2$ のサイズを求めます。
:::
