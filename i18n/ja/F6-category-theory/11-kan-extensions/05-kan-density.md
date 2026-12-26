---
title: 密度定理
---

このセクションでは、各プレシーブが表現可能なプレシーブの限界であることを示します。次に、小さなカテゴリの関手が米田埋め込みに沿ってすべてのプレシーブに拡張され、拡張は左随伴です。

## 表現可能なものの限界としてのプレシーブ

$\mathcal{C}$ を小さくし、$P$ を $\mathcal{C}$ (@def:yon-presheaf) のプレシーフとします。 $\pi \colon \operatorname{el}(P) \to \mathcal{C}$ を要素のカテゴリ (@def:yon-elements) からの射影 $(c, p) \mapsto c$ とします。各オブジェクト $(c, p)$ に対して、米田補題 (@thm:yon-lemma) は、$f \colon x \to c$ に対する $\hat{p}_x(f) = P(f)(p)$ を使用した変換 $\hat{p} \colon \mathsf{y}(c) \Rightarrow P$ を与えます。 $f \colon (c', p') \to (c, p)$ を $\operatorname{el}(P)$ の射とすると、$P(f)(p) = p'$ になります。 $g \colon x \to c'$の場合、
$$ \hat{p}_x(f \circ g) = P(g)(P(f)(p)) = P(g)(p') = \hat{p}'_x(g) . $$
したがって、$\hat{p} \circ \mathsf{y}(f) = \hat{p}'$、および変換 $\hat{p}$ は、$\mathsf{y} \circ \pi$ 上に頂点 $P$ を持つ円錐を形成します。

::: theorem thm:kan-density (密度定理)
$\mathcal{C}$ を小さくし、$P$ を $\mathcal{C}$ のプレシーフとします。ココネ $(\hat{p})$ はコリミット ココネであるため、
$$ P \cong \operatorname{colim}_{(c, p) \in \operatorname{el}(P)} \mathsf{y}(c) . $$ {#eq:kan-density}
各プレシーブは、表現可能なプレシーブの限界です。
:::

::: proof
@thm:lim-pointwise の双対により、各オブジェクト $x$ でのコリミットをチェックすれば十分です。 @prop:lim-set により、集合 $\mathsf{y}(c)(x) = \mathcal{C}(x, c)$ の極限は、射 $f \colon (c', p') \to (c, p)$ ごとに $[(c', p'), g] \sim [(c, p), f \circ g]$ によって生成される関係までの、$[(c, p), f]$ と $f \colon x \to c$ のペアの集合です。ココネは $[(c, p), f]$ を $P(f)(p)$ に送信します。 $\operatorname{el}(P)$ の射 $f \colon (x, P(f)(p)) \to (c, p)$ は $[(x, P(f)(p)), 1_x] \sim [(c, p), f]$ を与えます。したがって、各クラスには $[(x, q), 1_x]$ のペアが含まれており、マップはそれを $q$ に送信します。イメージ $q$ を持つ 2 つのクラスには両方とも $[(x, q), 1_x]$ が含まれているため、それらは等しく、マップは全単射です。
:::

::: lean thm:kan-density
:::

この結果は **密度定理** です。各プレシーブはそれらから接着されているため、表現可能なプレシーブは高密度になります。 @fig:kan-density は、$\mathsf{2}$ のプレシーフのコリミットを計算します。

::: figure fig:kan-density {fig=f6-kan-density width=0.95}
表現可能な範囲としてのカテゴリ $\mathsf{2}$ のプレシーフ $P$。左: 射 $u \colon 0 \to 1$ の、$P(1) = \{a\}$、$P(0) = \{b, c\}$、および $P(u)(a) = b$ を含むプレシーフ $P$ の要素 $\operatorname{el}(P)$ のカテゴリ。これには、オブジェクト $(0, b)$、$(0, c)$、および $(1, a)$ と、恒等ではない 1 つの射、$u \colon (0, b) \to (1, a)$ があります。右: $\operatorname{el}(P)$ のオブジェクトごとに 1 つずつ、表現可能な $\mathsf{y}(0)$、$\mathsf{y}(0)$、および $\mathsf{y}(1)$。 $(0, b)$ の $\mathsf{y}(0)$ のコピーは、$\mathsf{y}(u)$ に沿って $\mathsf{y}(1)$ に接着され、$(0, c)$ のコピーは離れたままになります。プログラムは各オブジェクトのコリミットを計算し、$0$ で $2$ 要素を見つけ、$1$ で $1$ 要素を見つけます。
:::

3 つの例が続きます。

1. *$\mathsf{2}$ のプレシーブ。* $\mathsf{2}$ のプレシーブはマップ $P(1) \to P(0)$ です。 @fig:kan-density により、$P(1)$ の要素ごとに $\mathsf{y}(1)$ のコピー 1 つと、$P(0)$ の要素ごとに $\mathsf{y}(0)$ のコピー 1 つから接着されます。
2. *グラフ。* 2 つの射 $s, t \colon 0 \to 1$ を持つ圏の場合、プレシーブは有向グラフです。表現可能な $\mathsf{y}(0)$ は 1 つの頂点であり、$\mathsf{y}(1)$ は 2 つの異なる端を持つ 1 つのエッジです。この定理は、ソース マップとターゲット マップに沿って貼り付けられた、各頂点ごとに 1 つの頂点と各エッジごとに 1 つのエッジから各グラフを構築します。
3. *グループ。* グループ $G$ の場合、$\mathsf{B}G$ のプリシーフは右側の $G$ セット $X$ であり、$\mathsf{y}(\ast)$ は右側からそれ自体に作用する $G$ です。 $\operatorname{el}(X)$ のオブジェクトは要素 $x$ であり、射 $x' \to x$ は $x g = x'$ を持つ $g$ です。したがって、$X$ は要素ごとに $G$ の 1 つのコピーから接着され、軌道 $x G$ は $x$ のスタビライザーまでの $G$ になります。

## 米田埋設に沿った延長

::: theorem thm:kan-yoneda-extension (米田埋設に沿った延長)
$\mathcal{C}$ を小さくし、$\mathcal{E}$ を局所的に小さく共完全にし、$F \colon \mathcal{C} \to \mathcal{E}$ を関手とする。

1. 左の Kan 拡張 $\operatorname{Lan}_{\mathsf{y}} F$ が存在し、点単位であり、
$$ (\operatorname{Lan}_{\mathsf{y}} F)(P) = \operatorname{colim}_{(c, p) \in \operatorname{el}(P)} F(c) . $$ {#eq:kan-realization}
その単位 $F \Rightarrow (\operatorname{Lan}_{\mathsf{y}} F) \circ \mathsf{y}$ は同型です。
2. 関手 $\operatorname{Lan}_{\mathsf{y}} F$ は、$R(e) = \mathcal{E}(F(-), e)$ を使用して $R \colon \mathcal{E} \to [\mathcal{C}^{\mathrm{op}}, \mathsf{Set}]$ に隣接したままになります。
3. 極限を保存する各関手 $L \colon [\mathcal{C}^{\mathrm{op}}, \mathsf{Set}] \to \mathcal{E}$ は、$L \circ \mathsf{y} \cong F$ とともに $\operatorname{Lan}_{\mathsf{y}} F$ と同型です。
:::

::: proof
$(\mathsf{y} \downarrow P)$ のオブジェクトは、$(c, a)$ と $a \colon \mathsf{y}(c) \Rightarrow P$ のペアです。米田補題により、ちょうど 1 つの $p \in P(c)$ に対して $a = \hat{p}$ になります。射 $(c, \hat{p}) \to (c', \hat{p}')$ は、$\hat{p}' \circ \mathsf{y}(f) = \hat{p}$ を含む $f \colon c \to c'$、つまり $P(f)(p') = p$ を含むものです。つまり、$\mathcal{C}$ よりも $(\mathsf{y} \downarrow P) \cong \operatorname{el}(P)$ です。カテゴリ $\operatorname{el}(P)$ は小さいため、コリミットが存在し、@thm:kan-pointwise でパート 1 が得られます。$\mathsf{y}$ は @sec:kan-pointwise によって完全に忠実 (@thm:yon-embedding) であるため、単位は同型です。

パート 2 では、コリミット @eq:kan-realization から $e$ までの射は、$R(e)(c)$ の要素である射 $F(c) \to e$ の族であるココネです。ココネ条件は、このファミリーが自然変換 $P \Rightarrow R(e)$ であることを示しており、@exr:kan-yoneda-unique が詳細を確認します。

パート 3 では、コリミット @eq:kan-density として $P$ を書き込みます。次に、$L(P) \cong \operatorname{colim} L(\mathsf{y}(c)) \cong \operatorname{colim} F(c)$、そしてこれらの同型は $P$ では自然です。
:::

::: lean thm:kan-yoneda-extension
:::

パート 3 では、$[\mathcal{C}^{\mathrm{op}}, \mathsf{Set}]$ は $\mathcal{C}$ の自由共補完であると述べています。つまり、コリミットを保持する関手は、表現可能な値によって決定されます。 @fig:kan-yoneda-extension は 1 つの拡張を計算します。

::: figure fig:kan-yoneda-extension {fig=f6-kan-yoneda-extension width=0.95}
2 つの射 $s, t \colon 0 \to 1$ を持つ圏の、米田埋め込みに沿った拡張。左: このカテゴリのプレシーフ $P$ は、頂点 $P(0)$、エッジ $P(1)$、および各エッジのソースとターゲットを示すマップ $P(s)$ および $P(t)$ を備えた有向グラフです。三角形には $3$ の頂点と $3$ のエッジがあります。右: 関手 $F$ は、$0$ を点に、$1$ を区間 $[0, 1]$ に、$s$ と $t$ をその両端に送信します。次に、$\operatorname{Lan}_{\mathsf{y}} F$ は各エッジの 1 つの区間をその 2 つの頂点の点に接着し、三角形を円に送信します。プログラムは、恒等ではない $6$ オブジェクトと $6$ 射を使用して、三角形の要素のカテゴリを構築します。オイラー特性 $0$ と各点の 2 つの端を使用して、接着された空間が接続されていることを確認します。
:::

3 つの例が続きます。

1. *正体* $F = \mathsf{y}$ の場合、コリミット @eq:kan-realization は @thm:kan-density による $P$ です。したがって、$R(Q)(c) = \operatorname{Nat}(\mathsf{y}(c), Q) \cong Q(c)$ 以降、$\operatorname{Lan}_{\mathsf{y}} \mathsf{y}$ は恒等関手であり、$R$ は恒等です。
2. *グラフとスペース* @fig:kan-yoneda-extension と同様に $F$ の場合、$\operatorname{Lan}_{\mathsf{y}} F$ は各頂点に 1 つの点と各エッジに 1 つの間隔を持つグラフをスペースに送信します。右随伴 $R$ は、頂点として $X$ の点、エッジとしてパス $[0, 1] \to X$ を持つ空間 $X$ をグラフに送信します。
3. *単純集合。* $\mathcal{C}$ を単体カテゴリとし、オブジェクトとしてチェーン $[n] = \{0 < 1 < \dots < n\}$ を、射として単調マップを使用します。そのプレシーブは単純なセットです。 $F([n])$ の場合、標準の $n$ シンプレックス、$\operatorname{Lan}_{\mathsf{y}} F$ は幾何学的実現、$R$ は空間の特異コンプレックスです。 $F([n])$ の場合、カテゴリとしてのチェーン $[n]$、$R$ はその神経に小さなカテゴリを送信します。

神経は、G5 の単純な手法の開始点です。

::: check chk:kan-density
1. $P$ を $P(1) = \{a, a'\}$ および $P(0) = \{b\}$ を持つ $\mathsf{2}$ のプリシーフとします。恒等ではない $\operatorname{el}(P)$ のオブジェクトと射をリストします。
2. $P$ を 1 つの頂点と 1 つのループを持つグラフとします。 $F$の場合は$(\operatorname{Lan}_{\mathsf{y}} F)(P)$を@fig:kan-yoneda-extensionのように記述します。
3. @fig:kan-yoneda-extension のグラフ関手 $F$ については、頂点 $x$ からそれ自体までの $R(X)$ の辺を記述します。
:::
