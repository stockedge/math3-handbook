---
title: 随伴等価性
---

カテゴリの等価性 (@def:eqv-equivalence) には 2 つの自然同型 $\eta \colon 1 \Rightarrow G \circ F$ と $\varepsilon \colon F \circ G \Rightarrow 1$ があり、それらをリンクする条件はありません。それらは、単位の形状と付属の単位の形状を持っています。このセクションでは、三角形の恒等性が維持され、各付加に等価性が含まれるように、いつでも $\varepsilon$ を変更できることを示します。

::: definition def:adj-adjoint-equivalence (随伴等価性)
$\mathcal{C}$ と $\mathcal{D}$ の間の*随伴等価**は、$F \colon \mathcal{C} \to \mathcal{D}$ との随伴 $F \dashv G$ であり、その単位 $\eta$ と対単位 $\varepsilon$ は自然同型です。
:::

::: lean def:adj-adjoint-equivalence
:::

随伴等価性は、追加の条件として三角形の恒等性を備えたカテゴリの等価性です。三角形の恒等式を反転すると、$F(\eta_X)^{-1} \circ \varepsilon_{F(X)}^{-1} = 1$ と $\eta_{G(Y)}^{-1} \circ G(\varepsilon_Y)^{-1} = 1$ が得られます。これらは、単位 $\varepsilon^{-1} \colon 1 \Rightarrow F \circ G$ と単位 $\eta^{-1} \colon G \circ F \Rightarrow 1$ の三角形恒等式であり、従って同値 $G \dashv F$ も同様です。

::: theorem thm:adj-adjoint-equivalence (すべての等価性は随伴等価性です)
$F \colon \mathcal{C} \to \mathcal{D}$ と $G \colon \mathcal{D} \to \mathcal{C}$ を、自然同型 $\eta \colon 1 \Rightarrow G \circ F$ と $\varepsilon \colon F \circ G \Rightarrow 1$ を伴う圏の同値とする。次に、$\eta$ と $\varepsilon'$ が付加 $F \dashv G$ の単位および結合単位となるような、自然な変換 $\varepsilon' \colon F \circ G \Rightarrow 1$ が 1 つだけ存在します。この $\varepsilon'$ は自然同型であるため、$F \dashv G$ は随伴同型であり、$G \dashv F$ も同様です。
:::

::: proof
関手 $G$ は、逆等価 $F$ および自然同型 $\varepsilon^{-1}$ および $\eta^{-1}$ を伴う等価の一部です。したがって、$G$ は @thm:eqv-criterion に完全に忠実です。

$X$を$\mathcal{C}$のオブジェクトとする。 $(F(X), \eta_X)$ が $X$ から $G$ への普遍的な矢印であることを示します。 $f \colon X \to G(Y)$にしましょう。射 $h \colon F(X) \to Y$ は、$G(h) = f \circ \eta_X^{-1}$ の場合に $G(h) \circ \eta_X = f$ を正確に満たします。 $G$ は完全に忠実であるため、ちょうど 1 つの $h$ がこの特性を持ちます。

@thm:adj-universal-arrows により、ユニバーサル矢印 $\eta_X$ は、$G$ と単位 $\eta$ の左随伴を与え、その関手は $\eta$ を自然にする唯一のものです。指定された $F$ により $\eta$ が自然になるため、左随伴は $F$ になります。 $\varepsilon'$ をこの付加の単位とします。 @thm:adj-unit-counit により、全単射 $\varphi(h) = G(h) \circ \eta_X$ によってカウント単位が固定されるため、一意になります。 $G$ は完全に忠実であるため、$\varepsilon'$ は @thm:adj-reflective による自然同型写像です。定理の前の発言により、$G \dashv F$。
:::

::: lean thm:adj-adjoint-equivalence
:::

特に、$F$ の逆等価は、$F$ の左随伴と右随伴の両方です。 @thm:adj-unique により、自然同型までユニークです。ここでは 3 つの例を示します。

1. *行列。* @thm:eqv-mat-vect、$G(V) = \dim V$、および $\varepsilon_V \colon K^n \to V$ では、標準基底を $V$ の選択された基底に送信します。ここでは $G \circ M = 1$、$\eta = 1$ では三角形の恒等式が保持されます。選択した $K^n$ のベースは標準のものなので、最初のアイデンティティである $\varepsilon_{K^n} = 1$ になります。 2 番目の $G(\varepsilon_V)$ は、標準基底と選択された基底の $\varepsilon_V$ の行列であり、単位行列です。したがって、この等価性はすでに随伴等価性です。
2. *予約注文。* @ex:eqv-preorder では、圏は予約注文であり、すべてのダイアグラムは交換され、三角形の恒等式はすべての選択に当てはまります。したがって、@sec:adj-galois のガロア接続の場合と同様、事前注文の各同値は随伴同値です。
3. *有限集合。* $\mathsf{FinOrd}$ を、集合 $\{1, \dots, n\}$ の $\mathsf{FinSet}$ の完全なサブカテゴリとする。包含 $I$ は等価です。 $n$ 要素を含む有限集合 $X$ ごとに、$\mathsf{FinOrd}$ の $X$ に対して $\beta_X = 1$ を使用して、全単射 $\beta_X \colon X \to \{1, \dots, n\}$ を選択します。このとき、$R(X) = \{1, \dots, n\}$ は、$R(f) = \beta_Y \circ f \circ \beta_X^{-1}$ とともに逆同値であり、$\beta$ は単位として単位をもつ随伴同値 $R \dashv I$ の単位です。

## 各付属語には等価性が含まれます

ユニットとカウンティが同型ではない付加物には、依然として等価性が含まれます。単位と計数が同型であるオブジェクトは、2 つの同等のカテゴリを形成します。

::: proposition prop:adj-fixed (The fixed objects of an adjunction) {lean="none: this library has only one step of the proof, not the equivalence of the two full subcategories"}
$F \dashv G$ を $F \colon \mathcal{C} \to \mathcal{D}$、単位 $\eta$、および単位 $\varepsilon$ の付属物とします。 $\mathcal{C}_1$ を、同型 $\eta_X$ を持つオブジェクト $X$ の $\mathcal{C}$ の完全なサブカテゴリとし、$\mathcal{D}_1$ を、同型 $\varepsilon_Y$ を持つオブジェクト $Y$ の $\mathcal{D}$ の完全なサブカテゴリとする。次に、$F$ は $\mathcal{C}_1$ を $\mathcal{D}_1$ に送信し、$G$ は $\mathcal{D}_1$ を $\mathcal{C}_1$ に送信し、$F$ と $G$ の制限により随伴等価 $\mathcal{C}_1 \simeq \mathcal{D}_1$ が形成されます。
:::

::: proof
$X$ を $\mathcal{C}_1$ にします。最初の三角形の恒等式は $\varepsilon_{F(X)} \circ F(\eta_X) = 1_{F(X)}$ となります。 $F(\eta_X)$ は同型であるため、$\varepsilon_{F(X)} = F(\eta_X)^{-1}$ も同型であるため、$F(X)$ は $\mathcal{D}_1$ に含まれます。同様に、2 番目の三角形恒等式により、$\mathcal{D}_1$ の $Y$ に対して $\eta_{G(Y)} = G(\varepsilon_Y)^{-1}$ が与えられるため、$G(Y)$ は $\mathcal{C}_1$ になります。 $\eta$ と $\varepsilon$ の制限は、制限された関手間の自然同型であり、これらは $\mathcal{C}$ と $\mathcal{D}$ で成立するため、三角形恒等式を満たします。したがって、それらは随伴等価関係を形成します。
:::

ガロア接続の場合、@prop:adj-galois-closure はさらに詳しく説明します。すべての要素 $f(x)$ は $\mathcal{D}_1$ にあり、すべての $g(y)$ は $\mathcal{C}_1$ にあります。マップのイメージの場合、@fig:adj-galois のように、$\mathcal{C}_1$ はファイバーの結合のセットであり、$\mathcal{D}_1$ はイメージのサブセットのセットです。代数的に閉じた体上の多項式のゼロセットと消失イデアルの場合、$\mathcal{C}_1$ は多項式のセットのゼロセットで構成されます。ヒルベルトのヌルステレンザッツは、$\mathcal{D}_1$ は過激な理想から構成されていると言っています。反射サブカテゴリの場合、$\varepsilon$ はどこでも同型であり、$\mathcal{C}_1$ は $\mathcal{A}$ のオブジェクトと同型のオブジェクトの完全なサブカテゴリです。アーベル化の場合、$\mathcal{C}_1$ はアーベル群を保持します。

## スカラーの拡張と制限 {#sec:adj-link-a6 link=A6}

このセクションはその章を A6 にリンクしており、本の残りの部分はそれに依存しません。 $\varphi \colon R \to S$ を可換環の準同型とする。 $S$ モジュール $N$ は、$r n = \varphi(r) n$ による $R$ モジュールであり、その [[restriction-of-scalars|restriction of scalars]] $\varphi^\ast N$ であり、$S$ 線形マップは $R$ 線形です。したがって、$\varphi^\ast$ は、$S$ モジュールから $R$ モジュールへの関手です。その左随伴は、A6 の [[extension-of-scalars|extension-of-scalars]] $M \mapsto S \otimes_R M$、@def:tnsm-extension-of-scalars です。

$R$ モジュール $M$ および $S$ モジュール $N$ の場合、全単射は次のようになります。
$$ \operatorname{Hom}_S(S \otimes_R M, N) \to \operatorname{Hom}_R(M, \varphi^\ast N) , \qquad h \mapsto (m \mapsto h(1 \otimes m)) . $$
その逆は、$R$ 線形 $g$ をマップ $s \otimes m \mapsto s g(m)$ に送信します。 $(s, m) \mapsto s g(m)$ は $R$ 双線形であり、$S$ 線形であるため、このマップは @thm:tnsm-universal によって存在します。純粋なテンソル $s \otimes m = s (1 \otimes m)$ は $S \otimes_R M$ (@sec:tnsm-construction) を生成するため、2 つのマップは逆になります。ユニットは$m \mapsto 1 \otimes m$、ユニット$S \otimes_R N \to N$は$s \otimes n \mapsto s n$です。 $R = S$ および $\varphi = 1$ の場合、カウント単位は @prop:tnsm-unit の同型 $R \otimes_R N \cong N$ です。

$\varphi \colon \mathbb{Z} \to \mathbb{Q}$ の場合、ユニット $M \to \mathbb{Q} \otimes_{\mathbb{Z}} M$ は $M$ のねじれを無効にします。 $\mathbb{Q}$ ベクトル空間にはねじれがないため、これは @sec:adj-reflective のねじれのないグループへの反映と一致し、その後に各 $n \ne 0$ による乗算を可逆にする 2 番目のステップが続きます。係数 $\mathbb{Q} \otimes_{\mathbb{Z}} N \to N$ は、各 $\mathbb{Q}$ ベクトル空間 $N$ の同型写像であるため、$\mathbb{Z} \to \mathbb{Q}$ に沿ったスカラーの制限は、@thm:adj-reflective によって完全に忠実になります。 $\mathbb{Q}$ ベクトル空間は、$\mathsf{Ab}$ の反射サブカテゴリを形成します。基底変更は左随伴であるため、直接和やコーカーネルなどの @thm:adj-preserves-limits によるコリミットを保持します。これは、塩基の変更によってコーカーネルが維持されるという 2 番目の証拠になります (A6、@thm:tnsm-right-exact)。

::: check chk:adj-equivalence
1. @fig:adj-galois と同様に、$F \dashv G$ を $f \colon \{1, 2, 3\} \to \{a, b, c\}$ の付加物 $f_\ast \dashv f^\ast$ とします。 @prop:adj-fixedの$\mathcal{C}_1$と$\mathcal{D}_1$のオブジェクトをリストします。
2. セットとスペースの間の付属語 $D \dashv U$ について、$\mathcal{C}_1$ および $\mathcal{D}_1$ とは何ですか?
3. $X$ を、$\mathsf{FinOrd}$ にない $2$ 要素のセットとする。上記の例 3 では、$\beta_X$ の選択肢はいくつありますか?また、それぞれは随伴等価性を示しますか?
:::
