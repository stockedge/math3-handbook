---
title: 日畳み込み
---

2 つの数値シーケンスには、$\sum_{i + j = n} a_i b_j$ という用語のコーシー積があります。セットの 2 つのシーケンスにも 1 つあります。置く
$$ (F * G)_n = \coprod_{i + j = n} F_i \times G_j . $$ {#eq:cody-cauchy-製品}
すべての $F_i$ と $G_j$ に 1 つの要素がある場合、$(F * G)_n$ の要素は、$(i, j)$ と $i + j = n$ の $n + 1$ ペアになります。数字で言えば、$(1, 1, 1, \ldots) * (1, 1, 1, \ldots) = (1, 2, 3, \ldots)$。 $\mathbb{N}$ の加算のみを使用しました。モノイダル圏はその代わりをすることができるでしょうか?

## 定義

::: definition def:cody-day (日畳み込み)
$\mathcal{A}$ を小さなモノイダル圏とし、$F, G \colon \mathcal{A} \to \mathsf{Set}$ を関手とします。それらの **Day 畳み込み** は関手です
$$ (F * G)(c) = \int^{a, b} \mathcal{A}(a \otimes b, c) \times F(a) \times G(b) . $$ {#eq:cody-day}
単位は関手 $J = \mathcal{A}(I, -)$ です。
:::

$(F * G)(c)$ の要素は、$x \in F(a)$、$y \in G(b)$ および射 $h \colon a \otimes b \to c$ (@fig:cody-day) を持つクラス $[h; x, y]$ です。方程式 $i + j = n$ の代わりにマップが使用されます。 $x * y = [1_{a \otimes b}; x, y] \in (F * G)(a \otimes b)$と書きます。次に $[h; x, y] = h (x * y)$ となるため、要素 $x * y$ は $F * G$ を生成します。コエンドの接着ルールは次のようになります。
$$ (f x) * (g y) = (f \otimes g)(x * y) . $$ {#eq:cody-day-rule}

::: figure fig:cody-day {fig=f14-cody-day width=0.9}
有限集合および全単射の Day 畳み込みの要素。ツリー $x$ および $y$ には、ラベル $a = \{1, 2, 3\}$ および $b = \{1, 2\}$ が付いています。素結合から $c = \{p, q, r, s, t\}$ への全単射 $h$ は、新しいラベルを与えます。
:::

::: lemma lem:cody-day-maps (1 日の畳み込みによるマップ)
$H \colon \mathcal{A} \to \mathsf{Set}$ を関数とします。ルール $\psi(x, y) = t(x * y)$ は、マップのファミリーへの自然変換 $t \colon F * G \to H$ からの全単射です。
$$ \psi_{a, b} \colon F(a) \times G(b) \to H(a \otimes b) , \quad \text{natural in } a \text{ and } b . $$ {#eq:cody-day-maps}
:::

::: proof
@eq:cody-day-rule なら、$\psi$ が自然です。 $t(h (x * y)) = h \, \psi(x, y)$なので、$t$が決まります。逆に、$\psi$ が与えられたとして、この式で $t$ を定義します。接着を尊重します: $h (f \otimes g) \psi(x, y) = h \, \psi(f x, g y)$。 $c$では$k$が$h (x * y)$を$(k h)(x * y)$に送信するので当然です。
:::

## モノイド構造

::: theorem thm:cody-day (日)
$\mathcal{A}$ を小さなモノイダル圏とする。

1. カテゴリ $[\mathcal{A}, \mathsf{Set}]$ は、製品 $*$ およびユニット $J$ を含むモノイドです。その構造は式によって決まります
$$ \alpha((x * y) * z) = \alpha^{-1}_{a, b, c} (x * (y * z)) , \quad \lambda(1_I * x) = \lambda_a^{-1} x , \quad \rho(x * 1_I) = \rho_a^{-1} x $$ {#eq:cody-day- Structure}
$x \in F(a)$、$y \in G(b)$、$z \in H(c)$用。
2. 両側が閉まっています。 $\operatorname{Nat}(F * G, H) \cong \operatorname{Nat}(F, [G, H])$ と $G, HZXQ0QXZ = \operatorname{Nat}(G, H(a \otimes -))$ があり、関手 $F * -$ には、$b$ の関手である右随伴 $H \mapsto \operatorname{Nat}(F, H(- \otimes b))$ があります。
3. $\mathcal{A}$ が編み込まれている場合、$[\mathcal{A}, \mathsf{Set}]$ は $\sigma(x * y) = \sigma_{b, a}(y * x)$ によって編み込まれます。 $\mathcal{A}$ が対称であれば、$[\mathcal{A}, \mathsf{Set}]$ も対称です。
4. 関手 $\mathsf{y} \colon \mathcal{A}^{\mathrm{op}} \to [\mathcal{A}, \mathsf{Set}]$、$a \mapsto \mathcal{A}(a, -)$ はモノイド関手です。その構造マップ $\mathcal{A}(a, -) * \mathcal{A}(b, -) \to \mathcal{A}(a \otimes b, -)$ は、$u * v$ を $u \otimes v$ に送信します。
:::

::: proof
*アソシエーター* @lem:cody-day-maps を 2 回使用します。各 $z \in H(c)$ について、$(F * G) * H$ から $K$ までのマップにより、マップ $F * G \to K(- \otimes c)$ が得られます。したがって、マップ $(F * G) * H \to K$ は自然ファミリー $F(a) \times G(b) \times H(c) \to K((a \otimes b) \otimes c)$ です。同様に、マップ $F * (G * H) \to K$ は、値が $K(a \otimes (b \otimes c))$ の自然ファミリーです。全単射 $K(\alpha_{a, b, c}^{-1})$ は 2 つを接続し、当然 $K$ になります。米田補題 (@cor:yon-iso) により、2 つの関手は同型です。 $K = F * (G * H)$ の場合、アイデンティティはファミリー $x * (y * z)$ に対応し、したがって $\alpha^{-1}_{a, b, c}(x * (y * z))$ に対応します。これが最初の式です。

*単位マップ。* $a$ および $b$ に含まれる自然ファミリー $\mathcal{A}(I, a) \times F(b) \to K(a \otimes b)$ は、変数 $a$ の米田補題により、自然ファミリー $F(b) \to K(I \otimes b)$ ($1_I$ での値) と同じになります。 $\lambda_b$ の場合、これは $F \to K$ のマップになります。したがって、$J * F \cong F$、$K = F$ の場合、ID は $1_I * x \mapsto \lambda_b^{-1} x$ になります。マップ $\rho$ も同様の方法で見つかります。式は、変換 $t * t'$ が $x * y$ を $t(x) * t'(y)$ に送信するため、$\alpha$、$\lambda$、および $\rho$ が $F$、$G$、および $H$ において自然であることを示しています。

*五角形と三角形。* 自然な変換は射の作用と相互作用するため、ジェネレーターで両方をチェックできます。 $((F * G) * H) * L$ の各要素は、射 $h$ に対して $h (((x * y) * z) * w)$ になります。五角形の周りの 2 つの方向は、$((x * y) * z) * w$ から $k (x * (y * (z * w)))$ に送信されます。ここで、$k$ は、$a \otimes (b \otimes (c \otimes d))$ から $((a \otimes b) \otimes c) \otimes d$ までの逆アソシエーターの 2 つの合成のうちの 1 つです。ステップ $\alpha * 1$ の場合、$\alpha^{-1}(u) * w = (\alpha^{-1} \otimes 1)(u * w)$ の形式で @eq:cody-day-rule が使用されます。 2 つの複合体は、$\mathcal{A}$ の五角形で等しくなります。

三角形の場合は $u \in J(a')$ とします。次に、$x * u = (1 \otimes u)(x * 1_I)$ となるため、要素 $(x * 1_I) * y$ は $(F * J) * G$ を生成します。マップ $\rho * 1$ は、そのような要素を $(\rho_a^{-1} \otimes 1)(x * y)$ に送信します。マップ $\alpha$ に $1 * \lambda$ を続けると、$\alpha^{-1}_{a, I, b} (1 \otimes \lambda_b^{-1})(x * y)$ が得られます。 2 つは $\mathcal{A}$ の三角形によって等しくなります。

*クローズド* @eq:cody-day-maps のようなファミリは、$x \in F(a)$ に変換 $\psi(x, -) \colon G \to H(a \otimes -)$ を与えます ($a$ では自然です)。これはマップ $F \to [G, H]$ であり、そのような各マップは 1 つのファミリーからのものです。反対側は、$x$ の代わりに $y$ を修正します。

*編み込み。* ファミリ $(x, y) \mapsto \sigma_{b, a}(y * x) \in (G * F)(a \otimes b)$ は自然なので、$\sigma \colon F * G \to G * F$ を定義します。逆に、$y * x$ を $\sigma_{b, a}^{-1}(x * y)$ に送信します。六角形 @eq:mcc-hexagon の場合は、$(x * y) * z$ を使用します。両側は
$$ \alpha^{-1}_{a, b, c} \, \sigma_{b \otimes c, a} \, \alpha^{-1}_{b, c, a} (y * (z * x)) \quad \text{and} \quad (\sigma_{b, a} \otimes 1) \, \alpha^{-1}_{b, a, c} \, (1 \otimes \sigma_{c, a}) (y * (z * x)) . $$
それらは、オブジェクト $b, c, a$ の場合、@def:mcc-braided のもう一方の六角形によって等しくなります。したがって、$*$ の各六角形は、$\mathcal{A}$ の他の六角形の後に続きます。対称の場合は $\sigma \sigma (x * y) = \sigma_{b, a} \sigma_{a, b} (x * y) = x * y$。

*米田* 2 変数の米田補題により、自然族 $\mathcal{A}(a, a') \times \mathcal{A}(b, b') \to K(a' \otimes b')$ は $K(a \otimes b)$ の要素、つまり写像 $\mathcal{A}(a \otimes b, -) \to K$ になります。したがって、マップ $u * v \mapsto u \otimes v$ は同型写像です。 $J$ というユニットは $\mathsf{y}(I)$ です。 $\mathcal{A}^{\mathrm{op}}$ では、アソシエーターは $\mathcal{A}$ の射 $\alpha^{-1}$ です。正方形 @eq:mnct-lax-assoc を中心に双方向で $(1_a * 1_b) * 1_c$ を $\alpha^{-1}_{a, b, c}$ に送信します。単位正方形の周囲の双方向で、ジェネレーターが $\lambda^{-1}_a$ と $\rho^{-1}_a$ に送信されます。
:::

## 畳み込み用のモノイド

::: theorem thm:cody-day-monoids (モノイドは緩いモノイドファンクターです)
$\mathcal{A}$ を小さなモノイダル圏とする。 $([\mathcal{A}, \mathsf{Set}], *, J)$ のモノイドの圏は、緩いモノイド関手 $\mathcal{A} \to \mathsf{Set}$ およびモノイド変換の圏と同型です。モノイド $(M, \mu, \eta)$ は、$\varphi(x, y) = \mu(x * y)$ および $\varphi_0 = \eta(1_I) \in M(I)$ を持つ関手 $M$ に対応します。
:::

::: proof
@lem:cody-day-maps により、マップ $\mu \colon M * M \to M$ は自然ファミリー $\varphi \colon M(a) \times M(b) \to M(a \otimes b)$ になります。米田の補題により、マップ $\eta \colon J \to M$ は $M(I)$ の要素 $\varphi_0$ になります。ジェネレーターに関する公理を比較します。

$(x * y) * z$ では、$\mu (\mu * 1) = \mu (1 * \mu) \alpha$ の 2 つの側面は $\varphi(\varphi(x, y), z)$ と $\alpha^{-1}_{a, b, c} \, \varphi(x, \varphi(y, z))$ です。 $\alpha_{a, b, c}$ を適用します。これは @eq:mnct-lax-assoc です。 $1_I * x$ では、$\mu (\eta * 1) = \lambda$ の両側は $\varphi(\varphi_0, x)$ と $\lambda_a^{-1} x$ です。これは @eq:mnct-lax-unit の半分であり、$\rho$ は残りの半分を与えます。変換 $t \colon M \to M'$ は、$t(\varphi(x, y)) = \varphi'(t x, t y)$ および $t(\varphi_0) = \varphi'_0$ の場合に限り、モノイドの射となります。 @eq:mnct-transformationです。
:::

::: example ex:cody-graded (段階的なモノイド、代数、空間)
$\mathcal{A} = \mathbb{N}$ を加算と恒等射のみで実行します。 @eq:cody-cauchy-product のモノイドは *段階的なモノイド* です。連想積 $M_i \times M_j \to M_{i + j}$ と $M_0$ の単位で $M_n$ を設定します。例は、長さ $n$ のワードの集合 $M_n$ です。空間 $K[M_n]$ と基底 $M_n$ は段階的代数 (@prop:mnct-compose) を形成します。

ベクトル空間、@eq:cody-day の $\otimes_K$ と $\oplus$、および $\mathcal{A}$ のみの恒等射を持つグループ $G$ を使用すると、$(V * W)_c = \bigoplus_{a b = c} V_a \otimes W_b$ が得られます。これは、@def:mnct-graded からの $G$ 段階化空間のテンソル積です。
:::

## 種

$\mathsf{Bij}$ を有限集合と全単射のカテゴリとし、素和集合を積とします。関手 $F \colon \mathsf{Bij} \to \mathsf{Set}$ は *種* [@joyal1981] です。 $F(U)$ は、$U$ というラベルが付いた木など、$U$ 上の一連の構造と考えてください。全単射はラベルを変更します。カテゴリ $\mathsf{Bij}$ は小さくありませんが、各オブジェクトは集合 $\{1, \ldots, n\}$ の 1 つと同型であるため、共終点が存在します。

::: proposition prop:cody-species (種の産物)
種 $F$ および $G$ と有限集合 $U$ の場合、自然な全単射が存在します。
$$ (F * G)(U) \cong \coprod_{S \subseteq U} F(S) \times G(U \setminus S) . $$ {#eq:cody-species}
$E(U) = \{\ast\}$、$\operatorname{Per}(U)$ を $U$ の順列のセット、$\operatorname{Der}(U)$ を固定小数点のない順列のセットとする。続いて$\operatorname{Per} \cong E * \operatorname{Der}$。
:::

::: proof
$h \colon A \amalg B \to U$ を全単射とします。 $[h; x, y]$ を、構造 $h|_A x$ および $h|_B y$ を持つサブセット $S = h(A)$ に送信します。全単射 $f$ と $g$ の場合、トリプル $(h (f \amalg g); x, y)$ と $(h; f x, g y)$ は同じイメージを持つため、マップは明確に定義されています。逆変換では、$(S, x, y)$ を $[\mathrm{id}; x, y]$ に送信します。ここで、$\mathrm{id}$ はマップ $S \amalg (U \setminus S) \to U$ です。実際、@eq:cody-day-rule は $[h; x, y] = [\mathrm{id}; h|_A x, h|_B y]$ になります。

$U$ の順列は、固定小数点の集合 $S$ と、固定小数点のない $U \setminus S$ の順列によって与えられます。ラベルの変更はこれを尊重します。
:::

$d_k$ を、固定小数点のない $k$ 要素の順列の数とする。 $n$ 要素の場合、$n! = \sum_{k} \binom{n}{k} d_{n - k}$ をカウントします。 $d_0, \ldots, d_4 = 1, 0, 1, 2, 9$ の場合、これは $24 = 1 \cdot 9 + 4 \cdot 2 + 6 \cdot 1 + 4 \cdot 0 + 1 \cdot 1$、つまり @fig:cody-species の 5 行になります。製品$*$はパワーシリーズ$\sum_n |F(\{1, \ldots, n\})| \, t^n / n!$の製品となります。

プログラムは@eq:cody-speciesに続きます。

```go file=examples/F14/species/species.go region=product
// Species lists the structures of one kind on a list of labels.
type Species func(labels []int) []string

// Product is the Day convolution: a structure of f on a part of the labels
// and a structure of g on the rest.
func Product(f, g Species) Species {
    return func(labels []int) (out []string) {
        for mask := range 1 << len(labels) {
            part, rest := split(labels, mask)
            for _, x := range f(part) {
                for _, y := range g(rest) {
                    out = append(out, x+" * "+y)
                }
            }
        }
        return out
    }
}
```

::: check chk:cody-day
1. 最後のエントリの後にゼロを入れて、サイズのシーケンスの $(1, 0, 2) * (0, 3, 1)$ を計算します。
2. $\mathcal{A} = \mathbb{N}$ にしましょう。 $J$ と $\mathsf{y}(n)$ とは何ですか? @thm:cody-day のパート 4 は何を言っていますか?
3. $n$ 要素を含むセット $U$ の $(E * E)(U)$ をカウントします。要素は何を説明するのでしょうか?
:::
