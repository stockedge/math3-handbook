---
title: 自明ではないアソシエータ
---

すべての例で、アソシエータは括弧のみを移動します。ベクトル空間の場合、五角形は $-\alpha$ で失敗しました。グレーディングでは、スカラーは次数に依存する可能性があります。 $G$ を中立要素 $1$ を持つグループとし、$\omega \colon G^3 \to K^\times$ を $K$ の非ゼロ要素へのマップとする。 $G$ のグレーディングされたスペースに配置します
$$ \alpha^\omega \colon (U \otimes V) \otimes W \to U \otimes (V \otimes W) , \qquad (u \otimes v) \otimes w \mapsto \omega(a, b, c) \, u \otimes (v \otimes w) $$ {#eq:mnct-アルファ-オメガ}
$u \in U_a$、$v \in V_b$、$w \in W_c$用。これはどの $\omega$ のモノイド カテゴリですか?

## $\omega$の方程式

::: definition def:mnct-cocycle (コサイクル、共境界)
$G$ をグループ、$K$ をフィールドとします。マップ $\omega \colon G^3 \to K^\times$ は、値が $K^\times$ である **グループ $G$ の 3 共サイクル** です。
$$ \omega(b, c, d) \, \omega(a, bc, d) \, \omega(a, b, c) = \omega(a, b, cd) \, \omega(ab, c, d) $$ {#eq:mnct-cocycle}
すべての$a, b, c, d \in G$に。すべての $a, b \in G$ に対して $\omega(a, 1, b) = 1$ であれば正規化されます。地図 $\beta \colon G^2 \to K^\times$ の境界は地図です
$$ \partial \beta (a, b, c) = \frac{\beta(b, c) \, \beta(a, bc)}{\beta(ab, c) \, \beta(a, b)} . $$ {#eq:mnct-coboundary}
:::

cocycle の積とその逆が cocycle です。正規化された共サイクルの場合、3 つの引数の 1 つが $1$ になるとすぐに、値は $1$ になります。これを確認するには、$b = 1$ を @eq:mnct-cocycle に入力すると、$\omega(1, c, d) = 1$ が得られ、次に $c = 1$ を入力すると、$\omega(a, b, 1) = 1$ が得られます。

::: theorem thm:mnct-vec-omega (自転車付きの傾斜スペース)
$\omega \colon G^3 \to K^\times$ をマップとします。したがって、$\alpha^\omega$ は、$G$ 段階化空間の自然同型写像です。

1. $\omega$ が 3-cocycle の場合、五角形は $\alpha^\omega$ に当てはまります。
2. 三角形は $\alpha^\omega$ に当てはまり、すべての $a, b \in G$ に対して $\omega(a, 1, b) = 1$ の場合、通常の単位は $\lambda$ と $\rho$ を正確にマップします。

したがって、正規化された 3 共サイクル $\omega$ ごとに、$\alpha^\omega$、$\lambda$、および $\rho$ による段階空間が線形モノイド カテゴリを形成します。私たちはそれを$\mathsf{Vect}_K(G, \omega)$と呼びます。
:::

::: proof
空間 $(U \otimes V) \otimes W$ は空間 $(U_a \otimes V_b) \otimes W_c$ の直接和であり、それぞれの空間 $\alpha^\omega$ は $\alpha$ にゼロ以外のスカラーを乗じたものです。したがって、それは同型写像であり、次数を維持します。段階空間の射も次数を保持するため、これらのスカラーと交換でき、$\alpha^\omega$ は自然です。

1. $u$、$v$、$w$、$x$ の度数を $a$、$b$、$c$、$d$ とします。どちらのルートも $((u \otimes v) \otimes w) \otimes x$ を $u \otimes (v \otimes (w \otimes x))$ の倍数に送信します。長いルートでは、$v \otimes w$ の次数が $bc$ であるため、3 つのエッジはスカラー $\omega(a, b, c)$、次に $\omega(a, bc, d)$ を与え、次に $\omega(b, c, d)$ になります。短いルートでは、$u \otimes v$ の度数が $ab$ であり、次に $\omega(a, b, cd)$ であるため、それらは $\omega(ab, c, d)$ になります。 @eq:mnct-cocycle が成立する場合、2 つのルートはこれらのベクトルに一致し、これらは空間に広がります。逆に、ベクトル $1$ を持つ $K_a$、$K_b$、$K_c$、および $K_d$ を取得します。ルートが一致する場合、スカラーは等しくなります。
2. $u$ の度数は $a$ 、$v$ の度数は $b$ とします。要素 $z \in K$ の次数は $1$ です。次に、$(1 \otimes \lambda) \circ \alpha^\omega$ は $(u \otimes z) \otimes v$ を $\omega(a, 1, b) \, u \otimes z v$ に送信し、$\rho \otimes 1$ はそれを $zu \otimes v$ に送信します。これらは、$\omega(a, 1, b) = 1$ であれば、すべての $u$、$z$、および $v$ に正確に一致します。

マップ $\alpha^\omega$、$\lambda$、および $\rho$ は同型写像であり、$\otimes$ はベクトル空間と同様に射写上で双線形です。
:::

各共サイクルは共境界 (@exr:mnct-normalize) で乗算した後に正規化されるため、正規化された共サイクルを維持しても何も失われません。

## コサイクルが重要になるのはどのような場合ですか?

製品マップを賢く選択すれば、$\omega$ を削除できるでしょうか?空間と地図上の恒等性であるモノイド関手を探します。

::: proposition prop:mnct-coboundary (境界を削除できる)
$\omega$ と $\omega'$ を、$K^\times$ の値で正規化された $G$ の 3 共サイクルとする。 $\omega'/\omega$ が共有境界である場合、段階空間の恒等関手は、厳密に強いモノイド関手 $\mathsf{Vect}_K(G, \omega) \to \mathsf{Vect}_K(G, \omega')$ に拡張されます。
:::

::: proof
$\varphi_{V, W} \colon V \otimes W \to V \otimes W$ を自然同型とする。寸法 $1$ を持つ $K_a \otimes K_b$ では、スカラー $\beta(a, b) \in K^\times$ です。 $v \in V_a$ および $w \in W_b$ には、射 $K_a \to V$、$1 \mapsto v$、および $K_b \to W$、$1 \mapsto w$ があります。彼らにとっての $\varphi$ の自然さは、$\varphi(v \otimes w) = \beta(a, b) \, v \otimes w$ になります。逆に、各マップ $\beta \colon G^2 \to K^\times$ は、この式により自然な同型写像を与えます。マップ $\varphi_0 \colon K \to K$ はスカラー $c \neq 0$ です。

$a$、$b$、$c'$ 度のベクトルについて、方程式 @eq:mnct-lax-assoc は次のようになります。
$$ \omega(a, b, c') \, \beta(ab, c') \, \beta(a, b) = \beta(a, bc') \, \beta(b, c') \, \omega'(a, b, c') . $$ {#eq:mnct-オメガ-ベータ}
ここで、左側の $F(\alpha)$ は $\alpha^\omega$ で、右側の $\alpha^{\omega'}$ はターゲットに属します。したがって、$\omega'/\omega = \partial(\beta^{-1})$ の場合、方程式は正確に当てはまります。このような関手が存在する場合、$\omega'/\omega$ は共有境界になります。

逆に、$\omega'/\omega$ を共有境界とし、$\partial(\beta^{-1})$ と書きます。すべての $a$ に対して $\beta(1, a) c = 1 = \beta(a, 1) c$ という単位方程式 @eq:mnct-lax-unit がまだ必要です。 $b = 1$を@eq:mnct-omega-betaに入れます。両方の共サイクルは正規化されているため、$\beta(a, c') \beta(a, 1) = \beta(a, c') \beta(1, c')$ になります。したがって、すべての $a$ および $c'$ は $\beta(a, 1) = \beta(1, c')$ になります。これらの値はすべて 1 つの数値 $b_0$ であり、$c = b_0^{-1}$ は単位方程式を解きます。
:::

共有境界による 3 共環の商は、グループ コホモロジー $H^3(G, K^\times)$ です。私たちはこの事実を利用しませんが、それが名前の理由です。

## 2 つの要素からなる群の符号

$\mathbb{Z}/2 = \{0, 1\}$と足し算で書きます。ニュートラル要素は $0$ になりました。

::: proposition prop:mnct-z2 (取り除くことのできない標識)
$\omega \colon (\mathbb{Z}/2)^3 \to K^\times$ を、$\omega(1, 1, 1) = -1$ と、他の 7 つのトリプルの値 $1$ を持つマップとします。正規化された3コサイクルです。 $K$ の特性が $2$ ではない場合、$\omega$ は共有境界ではありません。
:::

::: proof
$\omega(a, b, c) = (-1)^{abc}$があります。 @eq:mnct-cocycle については、$2$ を法とする指数を比較します。整数の合計と同様に、$2$ を法として $b + c$ を使用して計算できます。左辺には指数があります
$$ bcd + a(b + c)d + abc = bcd + abd + acd + abc , $$
右側には $ab(c + d) + (a + b)cd = abc + abd + acd + bcd$ があります。彼らは平等です。 $(a, 0, c)$ の値は $1$ であるため、$\omega$ は正規化されます。

$\beta \colon (\mathbb{Z}/2)^2 \to K^\times$ を任意のマップとします。 @eq:mnct-coboundary さんにより、
$$ \partial \beta(1, 1, 1) = \frac{\beta(1, 1) \, \beta(1, 0)}{\beta(0, 1) \, \beta(1, 1)} = \frac{\beta(1, 0)}{\beta(0, 1)} , \qquad \partial \beta(1, 0, 1) = \frac{\beta(0, 1) \, \beta(1, 1)}{\beta(1, 1) \, \beta(1, 0)} = \frac{\beta(0, 1)}{\beta(1, 0)} . $$
したがって、各共有境界は $\partial \beta(1, 1, 1) \cdot \partial \beta(1, 0, 1) = 1$ になります。ただし、$\omega(1, 1, 1) \, \omega(1, 0, 1) = -1$、$K$の$-1 \neq 1$。
:::

@fig:mnct-pentagon-z2 は、これが機能するのに、$-\alpha$ が機能しない理由を示しています。長いルートでは、中央のエッジに係数 $\omega(1, 1 + 1, 1) = \omega(1, 0, 1) = 1$ があるため、標識は 2 つだけ残り、それらはキャンセルされます。

::: figure fig:mnct-pentagon-z2 {fig=f14-mnct-pentagon-z2 width=0.95}
@prop:mnct-z2 の共環を持つ、$\mathbb{Z}/2$ の次数 $1$ の 4 つのベクトルの五角形。各コーナーは因子の次数を示し、各エッジの値は $\omega$ です。両方のルートの値の積は $1$ です。
:::

::: example ex:mnct-sixteen (16 の方程式)
$\mathbb{Z}/2$ の場合、条件 @eq:mnct-cocycle は $2^4 = 16$ 方程式のリストです。 $\omega$ または @prop:mnct-z2 については、そのうち 11 人が記号なしで $1 = 1$ と言い、5 人には記号が含まれています。 $(a, b, c, d) = (0, 1, 1, 1)$、$(1, 0, 1, 1)$、$(1, 1, 0, 1)$、および $(1, 1, 1, 0)$ の場合、各側に 1 つの係数 $-1$ があります。たとえば、$(1, 1, 0, 1)$ は次のようになります。
$$ \omega(1, 0, 1) \, \omega(1, 1, 1) \, \omega(1, 1, 0) = \omega(1, 1, 1) \, \omega(0, 0, 1) , \qquad 1 \cdot (-1) \cdot 1 = (-1) \cdot 1 . $$
$(1, 1, 1, 1)$ の式は図のとおりで、$(-1) \cdot 1 \cdot (-1) = 1 \cdot 1$ となります。

$2^8 = 256$ 関数 $(\mathbb{Z}/2)^3 \to \{1, -1\}$ があります。プログラムはそれらすべてを試します。まさに $8$ は共サイクルであり、これらのうちの $2$ は正規化されています: 定数 $1$ と $\omega$。
:::

## ペンタゴンのためのプログラム

$n$ 要素を持つ有限群の場合、コンピューターは $n^4$ 方程式 @eq:mnct-cocycle をチェックできます。 $\omega$ の値を、$m$ 次数の統一根 $\zeta$ の累乗とする。 $\omega(a, b, c) = \zeta^{w(a, b, c)}$ の指数 $w(a, b, c)$ モジュロ $m$ を格納するので、積は和になります。グループの乗算表 `g` を使用して、パッケージ `cocycle` は各 4 倍を計算します。

```go file=examples/F14/cocycle/cocycle.go region=pentagon
ab, bc, cd := g[a][b], g[b][c], g[c][d]
long = w(a, b, c) + w(a, bc, d) + w(b, c, d)
short = w(ab, c, d) + w(a, b, cd)
```

そして、`long` と `short` モジュロ $m$ を比較します。 $\mathbb{Z}/n$ の場合、加算のキャリーにより符号を一般化する共循環が得られます (@exr:mnct-z3)。

カテゴリ $\mathsf{Vect}_K(G, \omega)$ は、段階的空間と同じオブジェクト、射、および積を持ち、アソシエーターだけが異なります。第 2 章では、この記号を使用して、モノイド カテゴリをスケルトンに対して常に厳密にできるわけではないことを示します。第 5 章では、$V \otimes W$ の因数を交換する自然な方法があるのはどれかという質問が返されます。

::: check chk:mnct-cocycle
1. $\mathbb{Z}/2$、$(a, b, c, d) = (0, 1, 1, 1)$の場合は@eq:mnct-cocycleと、@prop:mnct-z2の$\omega$と書きます。
2. $K$ が特性 $2$ を持っているのに、なぜ $\omega$ が共有境界になるのでしょうか?
3. $G^3$ 上の定数マップ $\omega = -1$ はコサイクルですか? @sec:mnct-openingと比較してください。
:::
