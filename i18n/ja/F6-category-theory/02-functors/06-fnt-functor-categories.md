---
title: ファンクターのカテゴリ
---

自然な変換が構成され、各関手は恒等変換を持ちます。したがって、$\mathcal{C}$ から $\mathcal{D}$ までの関手はカテゴリのオブジェクトです。自然変換は、連続する 2 つの関手にわたる 2 番目の方法でも構成され、2 つの方法は交換則によって一致します。

## 縦構図

$F, G, H \colon \mathcal{C} \to \mathcal{D}$ を関手とし、$\alpha \colon F \Rightarrow G$ と $\beta \colon G \Rightarrow H$ を自然変換とします。垂直複合材 $\beta \circ \alpha \colon F \Rightarrow H$ にはコンポーネント $(\beta \circ \alpha)_X = \beta_X \circ \alpha_X$ があります。それは当然です: $f \colon X \to Y$ の場合、
$$ H(f) \circ \beta_X \circ \alpha_X = \beta_Y \circ G(f) \circ \alpha_X = \beta_Y \circ \alpha_Y \circ F(f) , $$
$\beta$ の 2 乗、次に $\alpha$ の 2 乗によって計算されます。恒等変換 $1_F$ には、コンポーネント $1_{F(X)}$ があります。

::: definition def:fnt-functor-category (ファンクターカテゴリ)
$\mathcal{C}$ を小さくし、$\mathcal{D}$ を局所的に小さくします。 **関手 カテゴリ** $[\mathcal{C}, \mathcal{D}]$ には、オブジェクトとして関手 $\mathcal{C} \to \mathcal{D}$ があり、射としての自然変換があり、垂直合成と恒等変換が含まれます。
:::

::: lean def:fnt-functor-category
:::

カテゴリの法則は、$\mathcal{D}$ で保持されるため、コンポーネントごとに保持されます。サイズの条件により各ホームセットがセットとなります。自然変換は、$\mathcal{C}$ のオブジェクトのセットによってインデックス付けされた射のファミリーであるため、$F$ から $G$ への変換は、セット $\mathcal{D}(F(X), G(X))$ の積のサブセットを形成します。 @thm:fnt-componentwise-iso により、$[\mathcal{C}, \mathcal{D}]$ の同型は自然な同型です。

::: example ex:fnt-functor-categories (ファンクターのカテゴリ)
1. $[\mathsf{B}G, \mathsf{Set}]$。オブジェクトは、@prop:fnt-actions による、セットに対する $G$ のアクションです。 $X$ と $Y$ の 2 つのアクション間の自然な変換 $\alpha$ には、マップ $\alpha \colon X \to Y$ という 1 つのコンポーネントがあります。 $g$ の自然性スクエアには $\alpha(g \cdot x) = g \cdot \alpha(x)$ と表示されます。したがって、射は同変写像であり、$[\mathsf{B}G, \mathsf{Set}]$ は $G$ セットのカテゴリです。
2. $[\mathsf{2}, \mathsf{Set}]$。オブジェクトはマップ $f \colon X_0 \to X_1$ です。 $f$ から $g \colon Y_0 \to Y_1$ への射は、可換平方である $g \circ a_0 = a_1 \circ f$ を含むマップ $a_0 \colon X_0 \to Y_0$ と $a_1 \colon X_1 \to Y_1$ のペアです。 $\mathsf{Set}$のarrowsのカテゴリです。
3. 個別カテゴリ $\mathcal{I}$ の場合は $[\mathcal{I}, \mathcal{D}]$。関手はオブジェクト $(D_i)_{i \in \mathcal{I}}$ のファミリーであり、チェックする正方形がないため、自然変換は射のファミリー $D_i \to E_i$ です。つまり、$[\mathcal{I}, \mathcal{D}]$ は $\mathcal{D}$ のコピーの製品です。
4. $[\mathsf{1}, \mathcal{D}]$ は $\mathcal{D}$ と同型です。$\mathsf{1}$ の関手は 1 つのオブジェクトを選択し、自然変換は 1 つの射を選択します。
:::

パッケージの関数 `SetNats` は、2 つの関手間の $[\mathcal{C}, \mathsf{FinSet}]$ の射をカウントします。 $3$ 要素のセットから 2 つの点を結合する $2$ 要素のセットに $0 \to 1$ をマップに送信する関手 $F \colon \mathsf{2} \to \mathsf{FinSet}$ の場合、$F$ から $F$ への $15$ の自然変換が見つかります。 @exr:fnt-count-nats は、手動で見つけるように要求します。

## 横構図

次に、2 つの関手を続けて配置します。 $F, G \colon \mathcal{C} \to \mathcal{D}$ を $\alpha \colon F \Rightarrow G$ に、$H, K \colon \mathcal{D} \to \mathcal{E}$ を $\beta \colon H \Rightarrow K$ にします。コンポジット $H \circ F$ および $K \circ G$ は、$\mathcal{C}$ から $\mathcal{E}$ に移行し、$HF(X)$ から $KG(X)$ に移行する方法は 2 つあります。
$$ K(\alpha_X) \circ \beta_{F(X)} = \beta_{G(X)} \circ H(\alpha_X) . $$
この方程式は射 $\alpha_X \colon F(X) \to G(X)$ に対する $\beta$ の自然性二乗であるため、この 2 つは一致します。

::: definition def:fnt-horizontal (横構図)
$\alpha \colon F \Rightarrow G$ と $\beta \colon H \Rightarrow K$ の **水平構成** は、コンポーネント $(\beta \ast \alpha)_X = K(\alpha_X) \circ \beta_{F(X)}$ を含む自然な変換 $\beta \ast \alpha \colon H \circ F \Rightarrow K \circ G$ です。
:::

::: lean def:fnt-horizontal
:::

それは当然です。$f \colon X \to Y$ の場合、$\beta \ast \alpha$ の 2 乗は、$K$ の下の $\alpha$ の 2 乗と、$F(f)$ での $\beta$ の 2 乗に分割されます。 2 つのケースにはそれぞれ独自の名前があります。関手 $H$ および $\alpha \colon F \Rightarrow G$ の場合、ウィスカー $H\alpha = 1_H \ast \alpha$ にはコンポーネント $H(\alpha_X)$ があります。 $\beta \colon H \Rightarrow K$ および関手 $F$ の場合、ウィスカー $\beta F = \beta \ast 1_F$ にはコンポーネント $\beta_{F(X)}$ があります。定義には$\beta \ast \alpha = K\alpha \circ \beta F$とあります。

::: example ex:fnt-horizontal (水平コンポジット)
グループ $G$ を $\mathcal{D} = \mathcal{E} = \mathsf{B}G$ とします。関手 $\mathsf{B}G \to \mathsf{B}G$ は $G$ の内部同型であり、それら 2 つの間の自然変換 $c \colon \chi \Rightarrow \omega$ は、すべての $g$ に対して $\omega(g) c = c \chi(g)$ を持つ要素 $c$ になります。 $\mathcal{C} = \mathsf{1}$にしましょう。関手 $\mathsf{1} \to \mathsf{B}G$ は 1 つのオブジェクトを選択し、それらの 2 つの間の自然な変換は任意の要素 $a \in G$ です。 $a$ と $c$ の水平方向の合成は $\omega(a) c$ で、これは $c \chi(a)$ と等しくなります。
:::

## 交換法

正方形内の 4 つの自然な変換は 2 つの順序で構成できます。 @fig:fnt-interchange が描いています。

::: figure fig:fnt-interchange {fig=f6-fnt-interchange width=0.85}
$\alpha \colon F \Rightarrow G$ および $\beta \colon G \Rightarrow H$ を含む 3 つの関手 $F, G, H \colon \mathcal{C} \to \mathcal{D}$、および $\gamma \colon I \Rightarrow J$ および $\delta \colon J \Rightarrow K$ を含む 3 つの関手 $I, J, K \colon \mathcal{D} \to \mathcal{E}$。プログラムは、グループ $S_3$ の @ex:fnt-horizontal の場合、すべての $\alpha$ と $\beta$ の場合、および $S_3$: $2412$ の 5 つの準同型間のすべての $\gamma$ と $\delta$ の交換則をチェックします。
:::

::: theorem thm:fnt-interchange (交換法)
@fig:fnt-interchangeの状況では、
$$ (\delta \circ \gamma) \ast (\beta \circ \alpha) = (\delta \ast \beta) \circ (\gamma \ast \alpha) . $$
:::

::: proof
両側は $I \circ F$ から $K \circ H$ になります。オブジェクト $X$ では、左側は次のようになります。
$$ K(\beta_X \circ \alpha_X) \circ \delta_{F(X)} \circ \gamma_{F(X)} = K(\beta_X) \circ K(\alpha_X) \circ \delta_{F(X)} \circ \gamma_{F(X)} . $$
右側は$K(\beta_X) \circ \delta_{G(X)} \circ J(\alpha_X) \circ \gamma_{F(X)}$です。 $\alpha_X$ に対する $\delta$ の自然性平方は $K(\alpha_X) \circ \delta_{F(X)} = \delta_{G(X)} \circ J(\alpha_X)$ であるため、2 つの辺は等しいです。
:::

::: lean thm:fnt-interchange
:::

法則によれば、関手と自然変換の図には、その部分が構成される順序に関係なく、1 つの複合体が含まれます。カテゴリ、ファ​​ンクター、および自然変換は、2 つのカテゴリの 3 つのレベルの構造を形成します。第 13 章では、Mathlib でこの構造を再び取り上げます。

::: check chk:fnt-functor-categories
1. $[\mathsf{B}(\mathbb{Z}/2), \mathsf{Set}]$ のオブジェクトと射を説明します。
2. $[\mathsf{2}, \mathsf{Set}]$ において、射 $(a_0, a_1)$ が同型射となるのはどのような場合ですか?
3. $\alpha \colon F \Rightarrow G$ と $H$ を関数とします。 $H\alpha$の成分を$X$に書き込み、$H\alpha$が自然であることを確認します。
:::
