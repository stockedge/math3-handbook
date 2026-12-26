---
title: ファンクター用の写真
---

関手 $\mathcal{C} \to \mathcal{C}$ は $F \otimes G = F \circ G$ と厳密なモノイダル圏を形成するため、それらを描画できます。付属関数など、異なる圏間に関手を描画することもできますか?

## 地域

はい、画像の各領域がカテゴリの場合は可能です。ストランド間の *領域* がカテゴリです。 *ストランド* は、右側の圏から左側の圏への関手です。 *ボックス*は自然な変換です。ストランドの単語 $F_1 \, F_2 \cdots F_n$ は複合 $F_1 \circ F_2 \circ \dots \circ F_n$ を意味するため、右端のカテゴリがソースになります。領域 $\mathcal{C}$ 内の空の単語は恒等関手 $1_{\mathcal{C}}$ を意味します。

$\theta \colon F \Rightarrow F'$ を含むレイヤー $(U, \theta, V)$ は、コンポーネント $U(\theta_{V(X)})$ を含む自然変換 $U \theta V \colon U F V \Rightarrow U F' V$ です。図はその層の複合体です。この移動では、$\psi \colon G \Rightarrow G'$ を $\theta$ の右側に立たせ、関手 $V$ を中央に置きます。次に、$(F' V \psi) \circ (\theta V G) = (\theta V G') \circ (F V \psi)$。どちらも $\theta$ と $V \psi$ (@thm:fnt-interchange) の水平方向の合成であるためです。したがって、交換の動きは自然な変換を変更しません。

$\mathcal{C}$ のオブジェクト $X$ は、$\mathcal{C}$ への射を 1 つ持つ圏からの関手です。画像の右端にストランドとして描画します。射 $X \to X'$ は、このストランド上のボックスになります。

## 付属品

$L \colon \mathcal{C} \to \mathcal{D}$ と $R \colon \mathcal{D} \to \mathcal{C}$ を関手とします。自然変換 $\eta \colon 1_{\mathcal{C}} \Rightarrow R L$ には、その上にストランドがなく、下に 2 つのストランドがあります。これを、$R$ として下から来て、上部で曲がり、$L$ として下に向かう 1 本の曲がったストランドとして描きます。円弧内の領域は $\mathcal{D}$ です。同様に、$\varepsilon \colon L R \Rightarrow 1_{\mathcal{D}}$ は $L$ として下降し、回転して $R$ として上昇するストランドで、内部に $\mathcal{C}$ があります。 @fig:strd-zigzag は両方を示します。

::: figure fig:strd-zigzag {fig=f14-strd-zigzag width=0.95}
2 つのジグザグ方程式。影付きの領域はカテゴリ $\mathcal{D}$ で、白い領域は $\mathcal{C}$ です。左: ストランド $L$ は $\varepsilon$ で上向きになり、$\eta$ で再び下向きになり、まっすぐに引くことができます。右: $R$ も同様で、右側が $\varepsilon$、左側が $\eta$ です。
:::

::: proposition prop:strd-adjunction (付属物は一対の曲がったストランドです)
$\mathcal{C}$ と $\mathcal{D}$ を関手 $L \colon \mathcal{C} \to \mathcal{D}$ と $R \colon \mathcal{D} \to \mathcal{C}$ を持つ局所的な小さなカテゴリとします。

1. $\eta \colon 1_{\mathcal{C}} \Rightarrow R L$ と $\varepsilon \colon L R \Rightarrow 1_{\mathcal{D}}$ を次のような自然な変換とします。
$$ (\varepsilon L) \circ (L \eta) = 1_L , \qquad (R \varepsilon) \circ (\eta R) = 1_R . $$ {#eq:strd-ジグザグ}
次に、$h \colon L(X) \to Y$ のマップ $\varphi(h) = R(h) \circ \eta_X$ は付加 $L \dashv R$ を形成します。 $k \colon X \to R(Y)$ の場合、その逆は $\varphi^{-1}(k) = \varepsilon_Y \circ L(k)$ です。
2. 各付加物 $L \dashv R$ はまさにそのようなペアの 1 つから来ており、このペアがそのユニットとカユニットです。
:::

::: proof
*パート 1.* 写真では、$h$ は、上にストランド $L$ および $X$、下にストランド $Y$ があるボックスです。 $\varphi(h)$ を形成するには、ストランド $L$ を $\eta$ で曲げ、$\varphi^{-1}(k)$ を形成するには、ストランド $R$ を $\varepsilon$ で折り曲げます。両方を $h$ に実行すると、ストランド $L$ には 2 つのターンが生じます。移動により、$h$ がターン $\varepsilon$ の下に来ます。次に、ストランドは左側の @fig:strd-zigzag のようになり、まっすぐに引っ張ります。数式では、
$$ \varepsilon_Y \circ L R(h) \circ L(\eta_X) = h \circ \varepsilon_{L(X)} \circ L(\eta_X) = h . $$
最初のステップは $\varepsilon$ の自然性である移動であり、2 番目のステップは @eq:strd-zigzag の最初の方程式です。 $k \colon X \to R(Y)$ の場合、ボックス $k$ がターン $\eta$ の上に移動し、2 番目の方程式が終了します。
$$ R(\varepsilon_Y) \circ R L(k) \circ \eta_X = R(\varepsilon_Y) \circ \eta_{R(Y)} \circ k = k . $$
したがって、2 つのマップは互いに逆になります。 @eq:adj-natural の場合は、$u \colon X' \to X$ および $k \colon Y \to Y'$ とします。それから
$$ \varphi(k \circ h \circ L(u)) = R(k) \circ R(h) \circ R L(u) \circ \eta_{X'} = R(k) \circ R(h) \circ \eta_X \circ u = R(k) \circ \varphi(h) \circ u , $$
ボックス $u$ が $\eta$ を通過した場所。したがって、$\varphi$ は付属物です。

*その 2.* $\varphi$ を付属語として、$\eta_X = \varphi(1_{L(X)})$ と $\varepsilon_Y = \varphi^{-1}(1_{R(Y)})$ を設定します。 $h \colon L(X) \to Y$ の場合、複合 $h \circ 1_{L(X)}$ の @eq:adj-natural は $\varphi(h) = R(h) \circ \eta_X$ になります。同様に、@eq:adj-natural-inverse は $\varphi^{-1}(k) = \varepsilon_Y \circ L(k)$ を与えます。 $u \colon X' \to X$ の場合、射 $\varphi(L(u))$ は最初の式により $R L(u) \circ \eta_{X'}$ となり、@eq:adj-natural により $\eta_X \circ u$ となります。したがって、$\eta$ は自然であり、$\varphi^{-1}$ と同じ議論により、$\varepsilon$ が自然であることがわかります。現在は$1_{R(Y)} = \varphi(\varepsilon_Y) = R(\varepsilon_Y) \circ \eta_{R(Y)}$と$1_{L(X)} = \varphi^{-1}(\eta_X) = \varepsilon_{L(X)} \circ L(\eta_X)$です。これらは方程式 @eq:strd-zigzag です。パート 1 と同様に、各ペアで $\varphi(1_{L(X)}) = \eta_X$ と $\varphi^{-1}(1_{R(Y)}) = \varepsilon_Y$ が保持されるため、このペアは一意です。
:::

これも @thm:adj-unit-counit です。三角形の恒等式は 1 つのルールです。*曲がったストランドはまっすぐに引っ張ることができます*。

::: example ex:strd-nested (2つの付属物)
$L \dashv R$ を上記と同様にし、$L' \colon \mathcal{D} \to \mathcal{E}$ および $R' \colon \mathcal{E} \to \mathcal{D}$ を $\eta'$ および $\varepsilon'$ との 2 番目の付加 $L' \dashv R'$ とします。 $L' L \dashv R R'$ のユニットは、以下のストランド $R \, R' \, L' \, L$ を含む画像でなければなりません。 $\eta$ の円弧の中に $\eta'$ の円弧を描きます。これは $(R \eta' L) \circ \eta$ で、外側から内側に向​​かって $\mathcal{C}$、$\mathcal{D}$、$\mathcal{E}$ の領域になります。係数 $\varepsilon' \circ (L' \varepsilon R')$ は、$\varepsilon'$ の円弧内の $\varepsilon$ の円弧です。 $L' L$ のジグザグでは、2 本の平行なストランドが次々に真っ直ぐに引っ張られます (@exr:strd-composite)。
:::

## 付加物のモナド

付加物 $L \dashv R$ は、単位 $\eta$ と積 $\mu = R \varepsilon L$ (@thm:mnd-from-adjunction) をもつ $\mathcal{C}$ 上のモナド $T = R L$ を与えます。 @fig:strd-monad では、製品 $\mu$ には上記の 4 つのストランド $R \, L \, R \, L$ があり、$\varepsilon$ は中央の 2 つのストランドを結合します。

::: figure fig:strd-monad {fig=f14-strd-monad width=0.95}
付加物のモナド $T = R L$。影付きの領域は $\mathcal{D}$ です。左から右へ: ユニット $\eta$。製品$\mu = R \varepsilon L$;そして結合法則の両側、つまり 2 つのターンが異なる高さに立っています。
:::

写真は@def:mnd-monadの法則を証明しています。

- *結合法則。* $\mu \circ T \mu$ と $\mu \circ \mu T$ は両方とも、上記の 6 つのストランドと、ストランド 2 と 3 およびストランド 4 と 5 の $\varepsilon$ の 2 つのコピーを持っています。サイドは 2 つのコピーの順序が異なり、これは 1 つの交換の動きです。
- *単位の法則* $\mu \circ \eta T$ では、ストランド $R$ は 2 つのターンを持ち、@eq:strd-zigzag の 2 番目の方程式は $1_T$ を与えます。 $\mu \circ T \eta$ では、ストランド $L$ にそれらがあり、最初の方程式は $1_T$ を与えます。

::: check chk:strd-functors
1. $T = R L$ の写真の $R$ と $L$ の間の領域はどのカテゴリで、どれが外側ですか?
2. $\delta = L \eta R \colon L R \Rightarrow L R L R$を描きます。コモナド $L R$ は 1 つの交換手でどの法則を満たすでしょうか?
:::
