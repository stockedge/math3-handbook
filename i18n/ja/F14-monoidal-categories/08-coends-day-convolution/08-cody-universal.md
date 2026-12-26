---
title: Day 畳み込みの普遍的な性質
---

線形マップは基底の画像によって決定されます。コリミットを維持するプレシーブの関手は、表現可能な値の値によって決まります。これはモノイド関手にも当てはまりますか?

## プレシーブ

$\mathcal{A}$ を小さなモノイダル圏とする。 @thm:cody-day をモノイダル圏 $\mathcal{A}^{\mathrm{op}}$ に適用します。プレシーブで製品を取得します。
$$ (V * W)(c) = \int^{a, b} \mathcal{A}(c, a \otimes b) \times V(a) \times W(b) , $$ {#eq:cody-day-presheaf}
そして、米田埋め込み $\mathsf{y} \colon \mathcal{A} \to [\mathcal{A}^{\mathrm{op}}, \mathsf{Set}]$ は、$\mathsf{y}(a) * \mathsf{y}(b) \cong \mathsf{y}(a \otimes b)$、$u * v \mapsto u \otimes v$ を持つモノイド関手です。 $x \in V(a)$ および $y \in W(b)$ の場合、要素 $x * y$ は $(V * W)(a \otimes b)$ 内にあり、射は右から作用します。定理の公式は次のようになります。
$$ \alpha((x * y) * z) = (x * (y * z)) \, \alpha_{a, b, c} , \qquad \lambda(1_I * x) = x \lambda_a , \qquad \rho(x * 1_I) = x \rho_a . $$ {#eq:cody-プレシーフ構造}

例として、$\mathcal{A} = \mathbb{N}$ と $X$ を、$\otimes$ が保持する共積を持つモノイド カテゴリ $\mathcal{E}$ のオブジェクトであるとします。関手 $n \mapsto X^{\otimes n}$ はモノイドです。その構造マップは形式射であるため、それらの図は可換です (@cor:mlch-diagrams)。これは、次のようにセットのシーケンスに拡張されます。
$$ \widehat{F}(W) = \coprod_{n} W_n \cdot X^{\otimes n} , $$ {#eq:cody-power-series}
セットを係数として持つ $X$ のべき級数。 @eq:cody-cauchy-product、$\widehat{F}(V) \otimes \widehat{F}(W) \cong \widehat{F}(V * W)$ による。

## 定理

::: theorem thm:cody-day-universal (Day 畳み込みの普遍的性質)
$\mathcal{A}$ を小さなモノイダル圏とする。 $\mathcal{E}$ を局所的に小さい共完全なモノイド カテゴリとし、$\otimes$ が各変数の共制限を保持します。

1. $(F, \varphi, \varphi_0) \colon \mathcal{A} \to \mathcal{E}$ をモノイド関手とします。この場合、$\widehat{F} = - \otimes_{\mathcal{A}} F$ は、コリミットを維持するモノイド関手 $[\mathcal{A}^{\mathrm{op}}, \mathsf{Set}] \to \mathcal{E}$ であり、モノイド同型写像 $F \cong \widehat{F} \circ \mathsf{y}$ が存在します。
2. $\mathsf{y}$ に沿った制限は、モノイド関手 $\mathcal{A} \to \mathcal{E}$ の圏への限界を保つモノイド関手 $[\mathcal{A}^{\mathrm{op}}, \mathsf{Set}] \to \mathcal{E}$ の圏からの等価です。両方のカテゴリの射はモノイド変換です。
:::

::: proof
*表記法* $x \in V(a)$ の場合、$j_x \colon F(a) \to \widehat{F}(V) = \int^a V(a) \cdot F(a)$ を coend の構造マップとします。カウエッジ条件には、$f \colon a' \to a$ に対して $j_{x f} = j_x F(f)$ と記載されています。 $t \colon V \to V'$の場合は$\widehat{F}(t) j_x = j_{t(x)}$があります。 $\widehat{F}(V)$ のマップは $j_x$ でテストされます。関手 $\widehat{F}$ は、@prop:cody-tensor-hom によって限界を維持します。

*構造マップ。* $\otimes$ は各変数の限界を保持しているため、$\widehat{F}(V) \otimes \widehat{F}(W)$ は $(V(a) \times W(b)) \cdot (F(a) \otimes F(b))$ の余端であり、構造マップは $j_x \otimes j_y$ です。一方、@thm:cody-fubini と @thm:cody-co-yoneda によって、
$$ \begin{aligned} \widehat{F}(V * W) &= \int^c \Bigl( \int^{a, b} \mathcal{A}(c, a \otimes b) \times V(a) \times W(b) \Bigr) \cdot F(c) \\ &\cong \int^{a, b} (V(a) \times W(b)) \cdot \int^c \mathcal{A}(c, a \otimes b) \cdot F(c) \\ &\cong \int^{a, b} (V(a) \times W(b)) \cdot F(a \otimes b) . \end{aligned} $$
2 行目では、$S \cdot -$ と $- \cdot F(c)$ が coend を保持することを使用しています。最初の関手の場合、これは @sec:cody-co-yoneda のルール 3 であり、2 番目の関手は @eq:cody-copower によって $\mathcal{E}(F(c), -)$ に左随伴されます。このcoendの構造マップは$j_{x * y} \colon F(a \otimes b) \to \widehat{F}(V * W)$です。したがって、同型写像 $\varphi_{a, b}$ は次のような同型写像 $\widehat\varphi \colon \widehat{F}(V) \otimes \widehat{F}(W) \to \widehat{F}(V * W)$ を与えます。
$$ \widehat\varphi \, (j_x \otimes j_y) = j_{x * y} \, \varphi_{a, b} . $$ {#eq:コーディ・ハット・ファイ}
$V$や$W$では当然です。 $\widehat\varphi_0 = j_{1_I} \varphi_0 \colon I \to F(I) \to \widehat{F}(\mathsf{y}(I))$を入れてください。マップ $j_{1_a} \colon F(a) \to \widehat{F}(\mathsf{y}(a))$ は、@ex:cody-tensors による各 $a$ の同型写像です。

*公理* @eq:mnct-lax-assoc の両辺を $(j_x \otimes j_y) \otimes j_z$ で合成します。 @eq:cody-hat-phi および @eq:cody-presheaf-structure により、
$$ \begin{aligned} \widehat{F}(\alpha) \, \widehat\varphi \, (\widehat\varphi \otimes 1) ((j_x \otimes j_y) \otimes j_z) &= \widehat{F}(\alpha) \, j_{(x * y) * z} \, \varphi (\varphi \otimes 1) = j_{x * (y * z)} \, F(\alpha) \varphi (\varphi \otimes 1) , \\ \widehat\varphi \, (1 \otimes \widehat\varphi) \, \alpha \, ((j_x \otimes j_y) \otimes j_z) &= \widehat\varphi \, (j_x \otimes j_{y * z}) (1 \otimes \varphi) \, \alpha = j_{x * (y * z)} \, \varphi (1 \otimes \varphi) \alpha . \end{aligned} $$
$F$ はモノイドであるため、彼らは同意します。左側のユニットの場合、
$$ \widehat{F}(\lambda) \, \widehat\varphi \, (\widehat\varphi_0 \otimes j_x) = \widehat{F}(\lambda) \, j_{1_I * x} \, \varphi (\varphi_0 \otimes 1) = j_x \, F(\lambda_a) \varphi (\varphi_0 \otimes 1) = j_x \lambda_{F(a)} = \lambda \, (1 \otimes j_x) . $$
右のユニットも同様です。したがって、$\widehat{F}$ はモノイド関手です。

*同型。* $\kappa_a = j_{1_a} \colon F(a) \to \widehat{F}(\mathsf{y}(a))$ と置きます。 $f \colon a \to b$の$\widehat{F}(\mathsf{y}(f)) j_{1_a} = j_f = j_{1_b} F(f)$ですから当然です。マップ $\mathsf{y}(a) * \mathsf{y}(b) \to \mathsf{y}(a \otimes b)$ は $1_a * 1_b$ を $1_{a \otimes b}$ に送信します。したがって、$x = 1_a$ および $y = 1_b$ の @eq:cody-hat-phi は、$\kappa$ が構造マップと互換性があり、ユニット条件が $\widehat\varphi_0$ の定義であることを示します。これはパート 1 を証明します。また、パート 2 の関手は本質的に全射であることも示しています。

*完全に忠実。* $L$ と $M$ を、コリミットを維持する $[\mathcal{A}^{\mathrm{op}}, \mathsf{Set}]$ 上のモノイド関手とし、$\tau \colon L \mathsf{y} \to M \mathsf{y}$ をモノイド変換とします。 $x \in V(a)$ の場合、$\hat x \colon \mathsf{y}(a) \to V$ を $\hat x(1_a) = x$ のマップにします。 @thm:kan-density により、$V$ は、マップ $\hat x$ を持つ要素 $x$ 上のプレシーブ $\mathsf{y}(a)$ の限界です。関手 $L$ はこの限界を維持します。したがって、すべての $x$ に対して、$\bar\tau_V L(\hat x) = M(\hat x) \tau_a$ を含むマップ $\bar\tau_V \colon L(V) \to M(V)$ が 1 つだけ存在します。マップ $\bar\tau_V$ は $V$ では自然であり、$\tau$ を拡張するものであり、唯一の選択肢です。

$\bar\tau$ がモノイドであることを示します。 @eq:mnct-transformation の 2 つのマップ $L(V) \otimes L(W) \to M(V * W)$ を考えてみましょう。 $\otimes$ と $L$ はコリミットを保持しているため、マップ $L(\hat x) \otimes L(\hat y)$ はコリミットの構造マップです。したがって、これらのマップを比較するだけで十分です。当然のことながら、$V = \mathsf{y}(a)$、$W = \mathsf{y}(b)$ の場合になります。そこには $\mathsf{y}(a) * \mathsf{y}(b) \cong \mathsf{y}(a \otimes b)$ があり、$\tau$ はモノイドです。ユニットは$\mathsf{y}(I)$ですので、$\bar\tau$のユニット条件は$\tau$のユニット条件となります。
:::

ブライアン・デイは 1970 年にこの畳み込みを発見しました [@day1970]。普遍的な性質はイムとケリー [@imkelly1986] によるものです。

::: example ex:cody-free-monoid (自由モノイド)
@eq:cody-power-series では、$W = E$ をシーケンス $(1, 1, 1, \ldots)$ とします。これは $*$ のモノイドです。各積 $E_i \times E_j \to E_{i + j}$ は、1 つの要素を持つセットへの唯一のマップです。モノイド関手はモノイドをモノイドに送信するため、$\widehat{F}(E) = \coprod_n X^{\otimes n}$ は $\mathcal{E}$ のモノイドになります。この製品は$X^{\otimes i} \otimes X^{\otimes j}$から$X^{\otimes (i + j)}$に加わります。 $\mathcal{E} = \mathsf{Set}$ の場合、アルファベット $X$ の単語のモノイドであり、$\mathcal{E} = \mathsf{Vect}_K$ の場合、$X$ のテンソル代数です。
:::

::: check chk:cody-universal
1. $\mathcal{E} = \mathsf{Set}$ とし、$X$ に $3$ 要素を持たせます。 $\widehat{F}(E)$の次数$4$の部分はいくつの要素がありますか?
2. $\otimes$ が各変数の限界を維持するという証明はどこで使用されますか?
3. $L$ をコリミットを維持するプレシーブ上の緩いモノイド関手とし、$L \circ \mathsf{y}$ を強いモノイド関数とします。 $L$ が強いモノイドであることを示します。
:::
