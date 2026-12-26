---
title: 直接画像と逆画像
---

このセクションでは、連続マップ $f \colon X \to Y$ に沿ってシーブを移動します。 $X$ の層は開集合のプリイメージによって前方に押し出され、$Y$ の層は細菌によって後退され、2 つの関手は隣接しています。

## 2 つの関手

::: definition def:shv-images (正像と逆像)
$f \colon X \to Y$ を連続とする。 $X$ 上の束 $F$ の場合、**束の直接イメージ** $f_\ast F$ は、$f_\ast F(V) = F(f^{-1}(V))$ および $F$ の制限マップを備えた $Y$ 上の束です。 $Y$ 上の束 $G$ の場合、**束の逆イメージ** $f^{-1} G$ はプレ束の束化です。
$$ P(U) = \operatorname{colim}_{V \supseteq f(U)} G(V) , $$ {#eq:shv-inverse-image}
$f(U)$ を含む $Y$ のオープン セット $V$ に対するコリミットを逆包含順に並べたものです。
:::

::: lean def:shv-images
:::

$f$ が連続 (@def:tmap-continuous) であるため、セット $f^{-1}(V)$ は開いており、$V$ の表紙のプリ画像は $f^{-1}(V)$ をカバーしているため、$f_\ast F$ は束です。 @eq:shv-inverse-image のコリミットは、ストークと同様にフィルタリングされます。各オープン $V \ni f(x)$ について、オープン セット $f^{-1}(V)$ には $x$ と $f(f^{-1}(V)) \subseteq V$ が含まれます。したがって、$x$ での $P$ のストークの二重コリミットは、$V \ni f(x)$ に対するコリミットであり、$P$ のストーク、および @thm:shv-sheafification による $f^{-1} G$ のストークは次のようになります。
$$ (f^{-1} G)_x \cong G_{f(x)} . $$ {#eq:shv-inverse-stalk}
エタレ空間の観点から見ると、$f^{-1} G$ は $\{ (x, g) : g \in G_{f(x)} \} \subseteq X \times \operatorname{Et}(G)$ から $X$ までのマップの連続セクションの束です。

::: theorem thm:shv-image-adjunction (逆イメージは正イメージに隣接して左に配置されます)
連続マップ $f \colon X \to Y$ の場合、逆イメージ $f^{-1} \colon \mathsf{Sh}(Y) \to \mathsf{Sh}(X)$ は直接イメージ $f_\ast \colon \mathsf{Sh}(X) \to \mathsf{Sh}(Y)$ (@def:adj-adjunction) に隣接したままになります。
:::

::: proof
$G$ を $Y$ の束とし、$F$ を $X$ の束とします。 @def:shv-sheafification により、射 $f^{-1} G \to F$ はプレシーブ $P \to F$ の射と一致します。コリミットの普遍的性質により、そのような射は、$f(U) \subseteq V$ に対するマップ $\alpha_{U, V} \colon G(V) \to F(U)$ のファミリーとなり、$U$ および $V$ の制限と互換性があります。射 $G \to f_\ast F$ はマップ $\beta_V \colon G(V) \to F(f^{-1}(V))$ の族であり、$V$ では自然です。これで、$U \subseteq f^{-1}(V)$ のときに $f(U) \subseteq V$ が正確に当てはまります。したがって、$\beta$ は $\alpha_{U, V}(t) = \beta_V(t)|_U$ を与え、$\alpha$ は $\beta_V = \alpha_{f^{-1}(V), V}$ を与えます。 2 つの割り当ては逆であり、$F$ と $G$ では自然です。
:::

::: lean thm:shv-image-adjunction
:::

@fig:shv-images は 2 つの関手を描画し、小さな場合の付加をチェックします。

::: figure fig:shv-images {fig=f6-shv-images width=0.95}
連続マップに沿った直接画像と逆画像。左: 連続マップ $f \colon X \to Y$ は、$f^{-1} \dashv f_\ast$ を含む直接イメージ $f_\ast \colon \mathsf{Sh}(X) \to \mathsf{Sh}(Y)$ と逆イメージ $f^{-1} \colon \mathsf{Sh}(Y) \to \mathsf{Sh}(X)$ を与えます。右: 離散空間 $\{p, q\}$ から点へのマップ $f$ の場合、$\{p, q\}$ 上の層 $F$ はセットのペアであり、$f_\ast F = F(p) \times F(q)$ です。 $|A| = 2$、$|F(p)| = 2$、および $|F(q)| = 3$ の場合、プログラムは $2^2 \cdot 3^2 = 36$ 射、$f^{-1} A \to F$ および $6^2 = 36$ マップの $A \to f_\ast F$ をカウントし、付属語の全単射がそれらに一致するかどうかを確認します。
:::

::: example ex:shv-images (3 組の画像)
1. *開いたサブセット。* 開いたセットの $j \colon U \to X$ を含める場合、$j_\ast F(V) = F(V \cap U)$。 $W \subseteq U$ オープンの場合、$W$ は $W$ を含む $X$ の最小のオープン セットであるため、$j^{-1} G(W) = G(W)$、$G$ の $U$ のオープン サブセットへの制限になります。
2. *ポイントへのマップ。* $f \colon X \to \{\ast\}$ の場合、$f_\ast F$ はグローバル セクションのセット $F(X)$ です。 @eq:shv-inverse-image のプレシーフは定数プレシーフ $P_A$ なので、@prop:shv-constant の $f^{-1} A = \underline{A}$ になります。付加文は、@fig:shv-images と同様に、射 $\underline{A} \to F$ は写像 $A \to F(X)$ であることを示しています。
3. ※ワンポイント※ $i \colon \{x\} \to X$の包含について、$i_\ast A$は@def:shv-skyscraperの超高層ビル層$x_\ast A$であり、その表記を説明します。 @eq:shv-inverse-stalk、$i^{-1} G = G_x$ による。付属すると $\operatorname{Hom}(G_x, A) \cong \operatorname{Hom}(G, x_\ast A)$ になります。
:::

$g \colon Y \to Z$ の場合、等号 $(g \circ f)^{-1}(W) = f^{-1}(g^{-1}(W))$ により $(g \circ f)_\ast = g_\ast \circ f_\ast$ が得られます。左随伴物は同型 $(g \circ f)^{-1} \cong f^{-1} \circ g^{-1}$ まで一致します。これは、随伴物は同型まで一意であるためです。

## 正則関数 {#sec:shv-link-n5 link=N5}

このセクションはその章を N5 にリンクしており、本の残りの部分は N5 に依存しません。 @prop:shv-continuous のように、正則であることがローカル条件であるため、$\mathbb{C}$ の開集合上の正則関数は束 $\mathcal{O}$ を形成します。 $z_0$ のジャームは、正の収束半径を持つ $z - z_0$ のべき級数です。恒等定理により、接続された開集合上のセクションは、ある点でのジャームによって決定されます。したがって、$C$ のエタレ空間とは異なり、$\mathcal{O}$ のエタレ空間はハウスドルフです。パスに沿ったジャームの解析的継続により、$\operatorname{Et}(\mathcal{O})$ の接続されたコンポーネントが追跡されます。 $1$ の対数のジャームの場合、この成分は対数のリーマン面、@fig:shv-covering の螺旋のような $\mathbb{C} \setminus \{0\}$ 上の空間です。 @prop:shv-exponential の複素指数と巻数は N5 で返されます。

G13 はリングの束からスキームを構築し、G7 は束を形成する品種の規則的な関数を研究します。 G4 は層を形成する多様体上の滑らかな関数で動作し、G5 は空間と局所的に一定の層をカバーします。

::: check chk:shv-images
1. $f \colon \{p, q\} \to \{\ast\}$ と図の束 $F$ の場合、$f^{-1} f_\ast F$ は何ですか?
2. $(0, 1)$ の $j$ を $\mathbb{R}$ に含める場合、$(-1, 2)$ 上の $j_\ast \underline{\mathbb{Z}}$ は何ですか?
3. $f$ が値 $y$ を持つ定数マップである場合、$x$ における $f^{-1} G$ のストークは何ですか?
:::
