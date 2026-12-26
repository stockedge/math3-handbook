---
title: 反変関手
---

一部の構造では矢印が逆になります。線形マップ $T \colon V \to W$ は、ターゲットのデュアルからソースのデュアルに向かうデュアル マップ $T' \colon W^{*} \to V^{*}$ を与えます。セット $f \colon X \to Y$ のマップは、$Y$ のサブセットを $X$ のサブセットに戻します。このようなルールは、反対のカテゴリの関手です。

## 定義

::: definition def:fnt-contravariant (反変関手)
$\mathcal{C}$ から $\mathcal{D}$ への **反変関手** は関手 $F \colon \mathcal{C}^{\mathrm{op}} \to \mathcal{D}$ です。
:::

::: lean def:fnt-contravariant
:::

書き出すと、反変関手は各オブジェクト $X$ にオブジェクト $F(X)$ を割り当て、$\mathcal{C}$ の各 $f \colon X \to Y$ に射 $F(f) \colon F(Y) \to F(X)$ を割り当てます。
$$ F(1_X) = 1_{F(X)} , \qquad F(g \circ f) = F(f) \circ F(g) . $$
$\mathcal{C}$ の $g \circ f$ は $\mathcal{C}^{\mathrm{op}}$ の $f \circ g$ であるため、コンポジットの順序は逆になります。 @def:fnt-functor の意味での関手は、違いを強調したい場合には共変と呼ばれます。

## 例

::: example ex:fnt-contravariant (反変関手)
1. *二重空間。* $K$ 上のベクトル空間 $V$ をその二重空間 $V^{*}$ に送信し、線形マップ $T \colon V \to W$ をその二重マップ $T' \colon W^{*} \to V^{*}$、$T'(\varphi) = \varphi \circ T$ (A2、@def:dual-map) に送信します。次に、$(S \circ T)'(\varphi) = \varphi \circ S \circ T = T'(S'(\varphi))$、つまり $(S \circ T)' = T' \circ S'$、そして $1_V' = 1_{V^{*}}$ となります。これは関手 $\mathsf{Vect}_K^{\mathrm{op}} \to \mathsf{Vect}_K$ です。
2. *反転イメージ* セット $X$ を $\mathcal{P}(X)$ に送信し、マップ $f \colon X \to Y$ をマップ $\mathcal{P}(Y) \to \mathcal{P}(X)$、$T \mapsto f^{-1}(T)$ に送信します。 $(g \circ f)^{-1}(T) = f^{-1}(g^{-1}(T))$ なので、これは関手 $\mathsf{Set}^{\mathrm{op}} \to \mathsf{Set}$、反変べき乗集合関手です。
3. *オープン セット。* スペース $X$ を、包含順に並べたオープン セットのセットに送信します。連続マップ $f \colon X \to Y$ は、$Y$ の開集合から $X$ の開集合への $U \mapsto f^{-1}(U)$ を与え、このマップは単調です。これは関手 $\mathsf{Top}^{\mathrm{op}} \to \mathsf{Pos}$ です。
4. *空間上の関数* 連続関数 $X \to \mathbb{R}$ のリング $C(X, \mathbb{R})$ に空間 $X$ を点ごとの和と積とともに送信します。連続マップ $f \colon X \to Y$ はマップ $C(Y, \mathbb{R}) \to C(X, \mathbb{R})$、$\varphi \mapsto \varphi \circ f$ を与えます。 $(\varphi \psi) \circ f = (\varphi \circ f)(\psi \circ f)$ なので、これは環準同型です。これは関手 $\mathsf{Top}^{\mathrm{op}} \to \mathsf{CRing}$ です。
:::

基底では、双対マップは転置された行列を持ちます。したがって、パート 1 では、$(BA)^{\mathsf T} = A^{\mathsf T} B^{\mathsf T}$ と書かれており、A1 はエントリを計算することでこれを証明しました。 @fig:fnt-dualは逆転を引きます。 @fig:fnt-power-set は、1 つのマップ上の 2 つの冪集合関手を比較します。直接イメージは前進し、逆イメージは後退します。

::: figure fig:fnt-dual {fig=f6-fnt-dual width=0.85}
矢印を反転する関手としての双対空間。上: 線形マップ $A \colon U \to V$ および $B \colon V \to W$。下: デュアル $A' \colon V^{*} \to U^{*}$、$B' \colon W^{*} \to V^{*}$、および $(BA)' = A' B'$。プログラムは、$\mathbb{Q}$ 上の $3 \times 2$ 行列と $2 \times 3$ 行列について、定義プロパティ $(A' \varphi)(u) = \varphi(Au)$ と法則 $(BA)^{\mathsf T} = A^{\mathsf T} B^{\mathsf T}$ をチェックします。
:::

::: figure fig:fnt-power-set {fig=f6-fnt-power-set width=0.9}
マップ上の 2 つの冪集合関手 $f \colon \{1, 2, 3\} \to \{a, b\}$ と $f(1) = f(2) = a$ および $f(3) = b$。直接イメージは $\{1, 2\}$ から $\{a\}$ に送信され、反転イメージは $\{b\}$ から $\{3\}$ に送信されます。プログラムは、最大 3 つの要素を含むセット間のすべてのマップについて、両方の関手の法則をチェックします。
:::

正像と逆像では保持するものが異なります。逆イメージは和集合、積集合、および補集合を保持し、直接イメージは和集合のみを保持します。したがって、$T \mapsto f^{-1}(T)$ はブール代数の準同型ですが、$S \mapsto f(S)$ は準同型ではありません。

## ホム関手

局所的に小さいカテゴリのすべてのオブジェクトは、$\mathsf{Set}$ に 2 つの関手をそれぞれ 1 つずつ与えます。

::: definition def:fnt-hom-functors (ホムファンクター)
$\mathcal{C}$ を局所的に小さいものとし、$X$ を $\mathcal{C}$ のオブジェクトとする。

1. **ホム関手** $\operatorname{Hom}(X, -) \colon \mathcal{C} \to \mathsf{Set}$ は、$Y$ を $\operatorname{Hom}(X, Y)$ に送信し、$g \colon Y \to Y'$ をマップ $h \mapsto g \circ h$ に送信します。
2. ホム関手 $\operatorname{Hom}(-, X) \colon \mathcal{C}^{\mathrm{op}} \to \mathsf{Set}$ は、$Y$ を $\operatorname{Hom}(Y, X)$ に送信し、$f \colon Y' \to Y$ をマップ $h \mapsto h \circ f$ に、$\operatorname{Hom}(Y, X)$ から $\operatorname{Hom}(Y', X)$ に送信します。
:::

::: lean def:fnt-hom-functors
:::

法則は結合性と $\mathcal{C}$: $(g' \circ g) \circ h = g' \circ (g \circ h)$ および $1 \circ h = h$ の恒等法則です。ダッシュは変数の位置を示します。

ホム関手はおなじみの関手を返します。 $\mathsf{Set}$ では、サブセットのインジケーター関数により、$\operatorname{Hom}(\{\ast\}, Y)$ は $Y$ と全単射され、$\operatorname{Hom}(Y, \{0, 1\})$ は $\mathcal{P}(Y)$ と全単射されます。 2 番目の全単射では、$h \mapsto h \circ f$ が反転イメージです。 $\mathsf{Vect}_K$ では、$\operatorname{Hom}(V, K)$ がデュアル スペース、$h \mapsto h \circ T$ がデュアル マップになります。 $\mathsf{Grp}$ では、$\mathbb{Z}$ からの準同型が $1$ の像によって固定されるため、$\operatorname{Hom}(\mathbb{Z}, G)$ は $G$ と全単射になります。したがって、双対空間、逆像、および基礎となる集合は、変装したホム関手です。第 4 章では、ホム関手と同型の関手について研究します。

::: check chk:fnt-contravariant
1. 直角回転を$T \colon \mathbb{R}^2 \to \mathbb{R}^2$とする。双対基底における $T'$ の行列は何ですか?
2. $f \colon \mathbb{Z} \to \mathbb{Z}$、$n \mapsto 2n$とします。 $3$ の倍数のセットの $f^{-1}$ と、同じセットの直接イメージを計算します。
3. $\mathsf{Set}$ には、$\operatorname{Hom}(\{0, 1\}, Y)$ と $g \colon Y \to Y'$ のマップ $h \mapsto g \circ h$ を記述します。
:::
