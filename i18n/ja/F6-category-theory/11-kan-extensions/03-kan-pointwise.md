---
title: 点ごとの公式
---

このセクションでは、Kan 拡張をカンマ カテゴリの限界として計算し、@sec:kan-induced の $G$ セットを再度見つけます。

## オブジェクト上のカンマカテゴリ

$K \colon \mathcal{C} \to \mathcal{D}$ を関手とし、$d$ を $\mathcal{D}$ のオブジェクトとします。コンマ範疇$(K \downarrow d)$は、$\mathcal{C}$のオブジェクト$c$と射$a \colon K(c) \to d$のペア$(c, a)$をオブジェクトとして持つ。射ＺＸＱ８ＱＸＺは、ＺＸＱ１１ＱＸＺとのＺＸＱ１０ＱＸＺの射ＺＸＱ９ＱＸＺである。カンマカテゴリ $(d \downarrow K)$ は、$X = d$ および $G = K$ の @def:aft-comma のカテゴリ $(X \downarrow G)$ です。そのオブジェクトは、$(c, a)$ と $a \colon d \to K(c)$ のペアです。

プロジェクション $P_d \colon (K \downarrow d) \to \mathcal{C}$ は $(c, a)$ を $c$ に送信します。射 $g \colon d \to d'$ は、射影と可換となる関手 $(c, a) \mapsto (c, g \circ a)$ を $(K \downarrow d)$ から $(K \downarrow d')$ に与えます。式の考え方は、$K$ の画像から $d$ に到達するために $a$ が各方法で $(\operatorname{Lan}_K F)(d)$ が $F(c)$ からマップを受信する必要があるということですが、それ以上は必要ありません。

## 式

::: definition def:kan-pointwise (点ごとの Kan 拡張)
$(L, \eta)$ を、$K$ に沿った $F \colon \mathcal{C} \to \mathcal{E}$ の左 Kan 拡張とする。 $\mathcal{D}$ の各オブジェクト $d$ の射
$$ \lambda_{(c, a)} = L(a) \circ \eta_c \colon F(c) \to L(d) , \qquad (c, a) \in (K \downarrow d) , $$
$F \circ P_d$ 上にココネを形成します。このココネが各 $d$ のコリミットである場合、拡張は **pointwise Kan 拡張** です。二重に、右 Kan 拡張 $(R, \varepsilon)$ は、射 $\varepsilon_c \circ R(a) \colon R(d) \to F(c)$ ($(d \downarrow K)$ の $(c, a)$ に対する) が各 $d$ の極限を形成するときに点的になります。
:::

::: lean def:kan-pointwise
:::

射は円錐を形成します。$h \colon (c, a) \to (c', a')$ の場合、$\eta$ の自然性により $L(a') \circ \eta_{c'} \circ F(h) = L(a') \circ L(K(h)) \circ \eta_c = L(a) \circ \eta_c$ が得られます。したがって、点単位の Kan 拡張は次のようになります。
$$ (\operatorname{Lan}_K F)(d) = \operatorname{colim}_{(c, a) \in (K \downarrow d)} F(c) , \qquad (\operatorname{Ran}_K F)(d) = \lim_{(c, a) \in (d \downarrow K)} F(c) . $$ {#eq:kan-pointwise}

::: theorem thm:kan-pointwise (点ごとの公式)
$K \colon \mathcal{C} \to \mathcal{D}$ と $F \colon \mathcal{C} \to \mathcal{E}$ を関手とし、$\mathcal{C}$ を小さくし、$\mathcal{D}$ を局所的に小さくします。 $\mathcal{D}$ の各オブジェクト $d$ について、$(L(d), \lambda^d)$ を $F \circ P_d$ の限界とします。次に、各 $g \colon d \to d'$ に対して $L(g) \circ \lambda^d_{(c, a)} = \lambda^{d'}_{(c, g \circ a)}$ などのこれらの値を持つ関手 $L$ が 1 つだけ存在します。 $\eta_c = \lambda^{K(c)}_{(c, 1_{K(c)})}$ の場合、$(L, \eta)$ のペアは、$K$ に沿った $F$ の点単位の左 Kan 拡張です。二重に、カテゴリ $(d \downarrow K)$ の制限により、点ごとに右 Kan 拡張が行われます。
:::

::: proof
$g \colon d \to d'$ の場合、射 $\lambda^{d'}_{(c, g \circ a)}$ は $F \circ P_d$ 上で円錐を形成するため、正確に 1 つの $L(g)$ が指定されたプロパティを持ちます。コリミットによる因数分解の一意性により、$L(g' \circ g) = L(g') \circ L(g)$ と $L(1_d) = 1_{L(d)}$ が得られます。 $\mathcal{C}$ の $f \colon c \to c'$ の場合、射 $f$ は $(c, K(f))$ から $(K \downarrow K(c'))$ の $(c', 1_{K(c')})$ になります。したがって、$L(K(f)) \circ \eta_c = \lambda^{K(c')}_{(c, K(f))} = \eta_{c'} \circ F(f)$、$\eta$ は自然です。また、$L(a) \circ \eta_c = \lambda^d_{(c, a)}$なので、@def:kan-pointwiseのココネはコリミット$\lambda^d$です。

$S \colon \mathcal{D} \to \mathcal{E}$ を関手とし、$\alpha \colon F \Rightarrow S \circ K$ とします。 $h \colon (c, a) \to (c', a')$ の場合は、$S(a') \circ \alpha_{c'} \circ F(h) = S(a') \circ S(K(h)) \circ \alpha_c = S(a) \circ \alpha_c$ があります。したがって、射 $S(a) \circ \alpha_c$ は $F \circ P_d$ 上で円錐を形成し、正確に 1 つの $\beta_d \colon L(d) \to S(d)$ に対して $\beta_d \circ \lambda^d_{(c, a)}$ として因数分解されます。 $g \colon d \to d'$ の場合、射 $S(g) \circ \beta_d$ と $\beta_{d'} \circ L(g)$ は、両方とも $S(g \circ a) \circ \alpha_c$ を与えるため、各 $\lambda^d_{(c, a)}$ で一致します。したがって、それらは等しく、$\beta$ が自然です。 $(c, 1_{K(c)})$ では、$\beta_{K(c)} \circ \eta_c = \alpha_c$、つまり @eq:kan-left が得られます。

$\beta'$ を $\beta' K \circ \eta = \alpha$ による別の変換とします。次に$\beta'_d \circ \lambda^d_{(c, a)} = \beta'_d \circ L(a) \circ \eta_c = S(a) \circ \beta'_{K(c)} \circ \eta_c = S(a) \circ \alpha_c$。したがって、因数分解の一意性により $\beta' = \beta$ になります。右漢拡張の証明は二重証明です。
:::

::: lean thm:kan-pointwise
:::

$\mathcal{C}$ は小さく、$\mathcal{D}$ は局所的に小さいため、カテゴリ $(K \downarrow d)$ は小さくなります。したがって、$\mathcal{E}$ が共完全 (@def:lim-complete) である場合、各関手 $F$ は、$K$ に沿った点単位の左 Kan 拡張を持ちます。 $F$ の 2 つの左 Kan 拡張は、単位を尊重する同型写像により同型であるため、この場合、$K$ に沿った $F$ のすべての左 Kan 拡張は点単位になります。 $\mathsf{Set}$ では、@prop:lim-set がコリミットを計算します。$(\operatorname{Lan}_K F)(d)$ は、$h \colon (c, a) \to (c', a')$ に対して $((c, a), x) \sim ((c', a'), F(h)(x))$ によって生成された同値関係までの、$((c, a), x)$ と $x \in F(c)$ のペアのセットです。

$K$ が完全に忠実である (@def:fnt-full-faithful) 場合、各 $a \colon K(c') \to K(c)$ はちょうど 1 つの $h \colon c' \to c$ に対して $K(h)$ であるため、オブジェクト $(c, 1_{K(c)})$ は $(K \downarrow K(c))$ の終端になります。終端オブジェクト $t$ を持つカテゴリに対するコリミットは、共投影 $1$ を伴う $t$ の値です。したがって、完全に忠実な $K$ に沿った点単位の左 Kan 拡張の単位 $\eta_c$ は同型であり、$\operatorname{Lan}_K F$ は同型までの $F$ の拡張です。

## インスタンス

@fig:kan-comma は、2 つのポーズセット間の関手のカンマ カテゴリを計算します。ポセットには射 $K(c) \to d$ が最大 1 つあるため、$(K \downarrow d)$ は要素 $c$ と $K(c) \le d$ の完全なサブポセットです。

::: figure fig:kan-comma {fig=f6-kan-comma width=0.95}
ポセット $x \le z \ge y$ からチェーン $0 < 1 < 2$ までの関手 $K$ のカンマ カテゴリ $(K \downarrow d)$。左: 関手 $K$ と $K(x) = 0$、$K(y) = 1$、および $K(z) = 2$。右: カンマ カテゴリ $(K \downarrow 0)$、$(K \downarrow 1)$、$(K \downarrow 2)$ とそのオブジェクトがインクで表示されています。それらには、$1$、$2$、$3$ オブジェクトと、$1$、$2$、$5$ 射があります。カテゴリ $(K \downarrow 1)$ は離散的であり、$(K \downarrow 2)$ には終端オブジェクト $z$ があるため、各 $F$ の $(\operatorname{Lan}_K F)(1) = F(x) \sqcup F(y)$ と $(\operatorname{Lan}_K F)(2) = F(z)$ になります。プログラムは、$F$ を $F(x) = \{0\}$ および $F(y) = F(z) = \{0, 1\}$ とともに受け取ります。ここで、$F(x \le z)$ は、$0$ を $0$ に送信し、$F(y \le z)$ が ID です。 $\operatorname{Lan}_K F$ と $\operatorname{Ran}_K F$ を計算し、サイズ $1$、$3$、$2$、$1$、$2$、$2$ を見つけます。
:::

さらに 3 つのインスタンスで、以前の結果に対して式をチェックします。

1. *Colimits.* $! \colon \mathcal{C} \to \mathsf{1}$ に沿って、射影 $(! \downarrow \ast) \to \mathcal{C}$ は同型であるため、@eq:kan-pointwise は @prop:kan-limits のように $\operatorname{colim} F$ を与えます。
2. *正体。* $1_{\mathcal{C}}$ に沿って、式は再び $F$ (@exr:kan-comma-identity) を与えます。
3. *誘導された $G$ 集合。* $i \colon \mathsf{B}H \to \mathsf{B}G$ に沿って、$(i \downarrow \ast)$ のオブジェクトは要素 $g \in G$ であり、射 $g' \to g$ は $g h = g'$ を持つ $h \in H$ です。したがって、$\mathsf{Set}$ のコリミットは $G \times X$ から $(g h, x) \sim (g, h \cdot x)$ までであり、これは @eq:kan-induced であり、$g'$ は $[g, x] \mapsto [g' g, x]$ によって動作します。二重に、$(\ast \downarrow i)$ は各 $h \in H$ に対して射 $g \to h g$ を持ち、その極限は $(x_g)$ と $x_{h g} = h \cdot x_g$ のファミリーの集合、つまり $\operatorname{Hom}_H(G, X)$ です。

::: check chk:kan-pointwise
1. @fig:kan-comma の関手 $K$ について、$(0 \downarrow K)$ のオブジェクトと射をリストします。 $F(x) \to F(z)$ と $F(y) \to F(z)$ の両方のマップが ID に等しい状態で、$|F(x)| = |F(y)| = |F(z)| = 2$ の $(\operatorname{Ran}_K F)(0)$ を計算します。
2. どの $c$ にも射 $K(c) \to d$ が存在しないとします。 $(\operatorname{Lan}_K F)(d)$ を見つけます。
3. $G = \mathbb{Z}/2$ と $H = \{0\}$ とします。式を使用して、$|X| = 3$ の $|(\operatorname{Lan}_i X)(\ast)|$ および $|(\operatorname{Ran}_i X)(\ast)|$ を見つけます。
:::
