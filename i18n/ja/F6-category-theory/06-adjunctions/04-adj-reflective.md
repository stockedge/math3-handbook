---
title: 反射サブカテゴリ
---

@prop:adj-abelianization では、右随伴はアーベル群を群に含めることです。アーベル群は $\mathsf{Grp}$ の [[サブカテゴリ全体|サブカテゴリ全体]] を形成し、左随伴により各グループが最良の方法でアーベル群になります。このセクションでは、この種の付属物について研究します。

::: definition def:adj-reflective (反射サブカテゴリ)
$\mathcal{A}$ を、包含関手 $I \colon \mathcal{A} \to \mathcal{C}$ を持つカテゴリ $\mathcal{C}$ の完全なサブカテゴリとする。 $I$ に左随伴 $R \colon \mathcal{C} \to \mathcal{A}$ がある場合、$\mathcal{A}$ は $\mathcal{C}$ の **反射サブカテゴリ** になります。 $R(X)$ は、$\mathcal{A}$ における $X$ の反映と呼ばれます。
:::

::: lean def:adj-reflective
:::

@thm:adj-universal-arrows により、$\mathcal{A}$ は、$\mathcal{C}$ の各オブジェクト $X$ が 1 つのプロパティを持つ $\mathcal{A}$ のオブジェクトへの射 $\eta_X \colon X \to R(X)$ を持つ場合に正確に反射されます。 $X$ から $\mathcal{A}$ のオブジェクトへの各射は、$\eta_X$ を通じて正確に 1 つの方法で因数分解されます。次の定理は、反射によって $\mathcal{A}$ のオブジェクトが変更されないことを示しています。これは、右付属物が完全に忠実であるすべての付属物に当てはまります。

::: theorem thm:adj-reflective (完全に忠実な随伴物)
$F \dashv G$ を付属語とし、$F \colon \mathcal{C} \to \mathcal{D}$、単位 $\eta$、単位 $\varepsilon$ とします。

1. 各 $\varepsilon_Y$ が同型である場合、$G$ は完全に忠実です。
2. 各 $\eta_X$ が同型である場合、$F$ は完全に忠実です。
:::

::: proof
1. $Y$と$Y'$を$\mathcal{D}$のオブジェクトとし、$b \colon Y \to Y'$とします。カウントは$\varepsilon_Y = \varphi^{-1}(1_{G(Y)})$です。 $u = 1$、$h = \varepsilon_Y$、$k = b$ を @eq:adj-natural に入れます。
$$ \varphi(b \circ \varepsilon_Y) = G(b) \circ \varphi(\varepsilon_Y) = G(b) . $$
したがって、$\mathcal{D}(Y, Y')$ から $\mathcal{C}(G(Y), G(Y'))$ へのマップ $b \mapsto G(b)$ は、マップ $\varepsilon_Y^\ast \colon b \mapsto b \circ \varepsilon_Y$ に全射 $\varphi$ が続きます。したがって、$\varepsilon_Y^\ast \colon \mathcal{D}(Y, Y') \to \mathcal{D}(F(G(Y)), Y')$ がすべての $Y$ および $Y'$ の全単射である場合、$G$ は完全に忠実になります。 $\varepsilon_Y$ が同型の場合、$\varepsilon_Y^{-1}$ との合成は $\varepsilon_Y^\ast$ の逆になります。逆に、各 $\varepsilon_Y^\ast$ を全単射とします。 $Y' = F(G(Y))$ には、$s \circ \varepsilon_Y = 1_{F(G(Y))}$ を備えた $s \colon Y \to F(G(Y))$ があります。次に$(\varepsilon_Y \circ s) \circ \varepsilon_Y = \varepsilon_Y = 1_Y \circ \varepsilon_Y$、$\varepsilon_Y^\ast$は$Y' = Y$、$\varepsilon_Y \circ s = 1_Y$と1対1なので。したがって、$\varepsilon_Y$ は逆 $s$ と同型写像です。
2. $a \colon X \to X'$を$\mathcal{C}$にします。ユニットは$\eta_{X'} = \varphi(1_{F(X')})$です。 $k = 1$、$f = \eta_{X'}$、$u = a$ を @eq:adj-natural-inverse: $\varphi^{-1}(\eta_{X'} \circ a) = F(a)$ に入れます。したがって、$a \mapsto F(a)$ はマップ $a \mapsto \eta_{X'} \circ a$ に全射 $\varphi^{-1}$ が続いたものになります。パート 1 と同様に、これらのマップは、各 $\eta_{X'}$ が同型である場合に、すべての $X$ および $X'$ の全単射になります。
:::

::: lean thm:adj-reflective
:::

反射サブカテゴリの場合、@thm:adj-reflective は、係数 $\varepsilon_A \colon R(I(A)) \to A$ が $\mathcal{A}$ の各オブジェクト $A$ の同型であることを示します。 2 番目の三角形恒等式 $I(\varepsilon_A) \circ \eta_{A} = 1_A$ により、$\eta_A$ も同型です。すでに $\mathcal{A}$ にあるオブジェクトは、それ自体のリフレクションです。

## 代数とトポロジーにおける 4 つの考察

アーベル群は、反射 $G \mapsto G^{\mathrm{ab}}$ と単位 $\pi_G$ を持つ、$\mathsf{Grp}$ の反射サブカテゴリを形成します。 @thm:adj-reflective が予測するように、@prop:adj-abelianization ではカウント単位は同型です。

ねじれのないアーベル群は、$\mathsf{Ab}$ の反射サブカテゴリを形成します。 $T(A)$ をアーベル群 $A$ の [[torsion-subgroup|torsion subgroup]]、有限次数の要素の集合とする。商 $A/T(A)$ にはねじれがありません。$n(a + T(A)) = 0$ と $n \ge 1$ の場合、$na$ は有限次数 $m$ を持つため、$mn a = 0$ と $a \in T(A)$ になります。ねじれなし群への準同型 $f \colon A \to B$ は、有限次数の要素を有限次数の要素 ($0$) に送信します。したがって、$f$ は $T(A)$ ではゼロであり、商マップ $A \to A/T(A)$ を正確に 1 つの方法で因数分解します。たとえば、$\mathbb{Z} \oplus \mathbb{Z}/6$ の反射は $\mathbb{Z}$ です。

ハウスドルフ空間は、$\mathsf{Top}$ の反射サブカテゴリ $\mathsf{Haus}$ を形成します。反射により、[[hausdorff-space|Hausdorff space]] への連続写像が分離できない点が特定されます。

::: proposition prop:adj-hausdorff (ハウスドルフの反射)
$X$ を位相空間とし、$E$ を商空間 $X/{\sim}$ がハウスドルフ空間となるような $X$ 上の同値関係 ${\sim}$ の集合とする。 $R$ を $E$ 内のすべての関係の交点とし、$q \colon X \to X/R$ を商マップとします。この場合、$X/R$ はハウスドルフ空間であり、ハウスドルフ空間 $H$ への各連続マップ $f \colon X \to H$ は、正確に 1 つの連続マップ $\bar f \colon X/R \to H$ の $\bar f \circ q$ になります。
:::

::: proof
$E$ の ${\sim}$ の場合、商マップ $X \to X/{\sim}$ は $R$ の各クラスで定数であるため、連続マップ $X/R \to X/{\sim}$ (G1、@thm:spq-quotient-universal) によって $q$ を因数分解します。これらのマップを組み合わせると、連続マップ $j \colon X/R \to \prod_{\sim \in E} X/{\sim}$ (@thm:spq-product-universal) が得られます。マップ $j$ は 1 対 1 です。$R$ の 2 つのクラスが同じイメージを持つ場合、それらのポイントは $E$ 内のすべての ${\sim}$ によって関連付けられるため、$R$ によって関連付けられます。ハウスドルフ空間の積はハウスドルフ空間であり、ハウスドルフ空間への連続注入のある空間はハウスドルフ空間です。なぜなら、素な開集合は素な開集合に引き戻されるからです。つまり、$X/R$ はハウスドルフ空間です。

$f \colon X \to H$を連続とし、$f(x) = f(x')$の場合は$x \sim_f x'$とします。 @thm:spq-quotient-universal により、$f$ は連続噴射 $X/{\sim_f} \to H$ を誘発するため、$X/{\sim_f}$ はハウスドルフ空間であり、${\sim_f}$ は $E$ 内にあります。したがって、$R \subseteq {\sim_f}$ および $f$ は、$R$ の各クラスで定数です。再び @thm:spq-quotient-universal、連続 $\bar f$ が 1 つだけ $f = \bar f \circ q$ になります。
:::

::: lean prop:adj-hausdorff
:::

4 番目の考察は、G1 の Stone-Čech コンパクト化です。 $\mathsf{CHaus}$ をコンパクト ハウスドルフ空間の $\mathsf{Top}$ の完全なサブカテゴリとする。 G1 は完全に通常の空間 $X$ に対して $\beta X$ を構築しますが、この構築はあらゆる空間で機能します。

::: proposition prop:adj-stone-cech (コンパクトなハウスドルフ空間は反射的です)
$X$ を位相空間とし、$J$ を連続マップ $X \to [0, 1]$ の集合とし、$e \colon X \to [0, 1]^J$ をマップ $e(x) = (u(x))_{u \in J}$ とします。 $\beta X$ を $e(X)$ のクロージャとします。この場合、$\beta X$ はコンパクト ハウスドルフ空間であり、コンパクト ハウスドルフ空間 $K$ への各連続マップ $f \colon X \to K$ は、正確に 1 つの連続マップ $\bar f \colon \beta X \to K$ の $\bar f \circ e$ になります。したがって、$\mathsf{CHaus}$ は $\mathsf{Top}$ の反射サブカテゴリです。
:::

::: proof
この$X$については、@thm:tych-stone-cechの証明の存在部分を読みます。この証明では、$X$ の完全な規則性を使用して、$e$ が埋め込みであることを示しています。残りの、$\beta X$ のコンパクトさ、$\bar f = e_K^{-1} \circ \varphi$ の構造、および $e(X)$ の密度からの独自性は、すべてのスペース $X$ に当てはまります。したがって、$(\beta X, e)$ は $X$ から包含 $\mathsf{CHaus} \to \mathsf{Top}$ への普遍的な矢印であり、@thm:adj-universal-arrows は左随伴 $\beta$ を与えます。
:::

::: lean prop:adj-stone-cech
:::

$X$ が完全に正則の場合、$e$ は埋め込みであり、$\beta X$ は G1 の [[stone-cech-compactification|Stone-Čech Compactification]] です。 $X$ がそうでない場合、ユニット $e$ はポイントを識別できます。 @fig:adj-stone-cech は、有限空間の極端なケースを示しています。有限ハウスドルフ空間は離散的であり、離散空間への連続写像は各[[top-component]](G1, @thm:tcon-image)上で一定である。有限の空間には有限の多くのコンポーネントがあり、それぞれが閉じているため、それぞれが開いています。したがって、$X$ からコンパクトなハウスドルフ空間への写像は、成分上で一定である場合に正確に連続的であり、有限空間の反映はその離散的な成分のセットです。

::: figure fig:adj-stone-cech {fig=f6-adj-stone-cech width=0.85}
ユニバーサル マップ $X \to \beta X$ と、コンパクトなハウスドルフ空間へのマップの拡張。左: ユニット $\eta \colon X \to \beta X$、$X$ からコンパクト ハウスドルフ空間 $K$ への連続マップ $f$、および $\bar f \circ \eta = f$ を備えた破線の 1 つの連続マップ $\bar f \colon \beta X \to K$。右: 有限空間の反射。有限ハウスドルフ空間は離散的であるため、$\beta X$ は $X$ の連結成分のセットであり、$\eta$ はその成分に点を送信します。ここで、$X$ には、点 $1$、$2$、$3$、$4$ と、$\{1\}$、$\{1, 2\}$、$\{3\}$、$\{3, 4\}$ によって生成された開集合が含まれます。プログラムは、最大 $3$ ポイントのトポロジをリストし、ハウスドルフのトポロジが離散的であることを確認します。次に、$3$ 点上の各 $29$ トポロジと、画像の空間 $X$ を取得します。それぞれについて、最大 $3$ 点を持つ離散空間 $K$ への連続マップがマップ $k \circ \eta$ であることを確認します。それぞれ、コンポーネントから $K$ までの 1 つのマップ $k$ に対応します。
:::

これらの場合、反射は $X$ の商、または $X$ のイメージの閉包になります。これは典型的なものです。反射の単位は、要素を識別するか制限を追加することによってプロパティを強制法します。

## 反射的ではないサブカテゴリ

フィールド間のリング準同型はフィールド準同型であるため、フィールドは $\mathsf{CRing}$ の完全なサブカテゴリ $\mathsf{Field}$ を形成します。このサブカテゴリは反射的ではありません。 $\mathbb{Z}$ の反映は、各準同型 $\mathbb{Z} \to L$ を体因数分解する準同型 $\mathbb{Z} \to K$ を持つ体 $K$ になります。 $\mathbb{Z}$ は $\mathsf{CRing}$ の初期値であるため、そのような $K$ は各フィールドに対してちょうど 1 つの準同型を持ちます。 @sec:adj-free と同様に、$K$ は $\mathbb{F}_2$ と $\mathbb{Q}$ の両方にマッピングされますが、これは不可能です。整数領域 $D$ の場合、分数体は異なる種類の反映であり、射として単射準同型写像を持ちます (@exr:adj-fractions)。

::: check chk:adj-reflective
1. ねじれのないアーベル群における $\mathbb{Z}/4 \oplus \mathbb{Z}^2 \oplus \mathbb{Q}/\mathbb{Z}$ の反射を計算します。
2. $X = \{1, 2\}$ をオープンセット $\varnothing$、$\{1\}$、$X$ とします。 $X$ のハウスドルフ反射と、$X$ から $3$ 点を持つ離散空間への連続マップの数を計算します。
3. @prop:adj-discrete-indiscrete の付属語 $D \dashv U$ では、$D$ は完全に忠実ですか? $U$ですか？ @thm:adj-reflectiveを使用してください。
:::
