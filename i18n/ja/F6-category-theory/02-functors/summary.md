---
title: 概要
---

- 関手 $F \colon \mathcal{C} \to \mathcal{D}$ は、オブジェクトをオブジェクトに、射を射に送信し、ソース、ターゲット、恒等性、および複合物 (@def:fnt-functor) を保持します。忘却関手、自由関手、アーベル化、パス コンポーネント $\pi_0$、パワー セット、およびモノトーン マップは関手です。関手は同型を同型 (@prop:fnt-preserves-iso) に送信します。これは、2 つのオブジェクトが同型でないことをテストします。
- 反変関手は矢印を逆にします。これは、$\mathcal{C}^{\mathrm{op}}$ (@def:fnt-contravariant) の関手です。双対マップ $T'$ を持つ双対空間 $V^{*}$、部分集合の逆像、空間の開集合、リング $C(X, \mathbb{R})$ は反変です。各オブジェクトは、共変および反変のホム関手 (@def:fnt-hom-functors) を与えます。
- 関手は、各ホーム集合上で単射的である場合は忠実であり、各ホーム集合上で全射的である場合は完全であり、その両方である場合 (@def:fnt-full-faithful) は完全に忠実です。具体的なカテゴリには、$\mathsf{Set}$ (@def:fnt-concrete) に対する忠実な関手があります。関手 $\mathrm{Mat}_K \to \mathsf{Vect}_K$ は完全に忠実です (@prop:fnt-mat-vect)。
- 関手 $\mathsf{B}G \to \mathsf{Set}$ は集合 (@prop:fnt-actions) に対する $G$ のアクションであり、$\mathsf{Vect}_K$ への関手は表現です。小さなカテゴリの関手は、その形状の図 (@ex:fnt-diagrams) です。
- 自然変換 $\alpha \colon F \Rightarrow G$ は、二乗が可換 (@def:fnt-natural) する射 $\alpha_X \colon F(X) \to G(X)$ の族です。商マップ $G \to G/G'$、マップ $V \to V^{**}$ (@thm:fnt-double-dual)、および行列式 (@prop:fnt-determinant) は自然です。 $\mathbb{Q}$ に関しては、同型写像 $V \to V^{*}$ の族は自然ではありません (@thm:fnt-no-natural-dual)。
- 自然変換は、各コンポーネントが同型 (@thm:fnt-componentwise-iso) である場合に、まさに自然同型です。
- 小さなカテゴリ $\mathcal{C}$ から $\mathcal{D}$ への関手と自然変換は、局所的に小さな $\mathcal{D}$ (@def:fnt-functor-category) の関手 カテゴリ $[\mathcal{C}, \mathcal{D}]$ を形成します。 $G$ セットは $[\mathsf{B}G, \mathsf{Set}]$ です。
- 自然変換も水平方向に合成され、$\beta \ast \alpha$ (@def:fnt-horizontal)、2 つの合成は交換則 (@thm:fnt-interchange) を満たします。
- 小カテゴリと関手はカテゴリ $\mathsf{Cat}$ を形成します。 2 変数の関手は製品カテゴリの関手であり、それらが交換されるときの部分関手によって決定されます (@thm:fnt-bifunctor)。ホム集合は関手 $\mathcal{C}^{\mathrm{op}} \times \mathcal{C} \to \mathsf{Set}$ (@ex:fnt-hom-bifunctor) を形成します。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\pi_0(X)$ |空間 $X$ | のパス コンポーネントのセット|
| $\mathcal{P}(X)$ |集合のべき乗集合、その部分集合の集合 | @sec:fnt-functors |
| $V^{*}$ |ベクトル空間の双対空間 | @sec:fnt-contravariant |
| $T'$ |線形マップの二重マップ | @sec:fnt-contravariant |
| $C(X, \mathbb{R})$ |空間上の連続実関数の環 $X$ | |
| $F \Rightarrow G$ |関手 $F$ から関手 $G$ への自然な変換 | |
| $[\mathcal{C}, \mathcal{D}]$ | $\mathcal{C}$ と $\mathcal{D}$ の 2 つのカテゴリの関手 カテゴリ。オブジェクトとして $\mathcal{C}$ から $\mathcal{D}$ までの関手を持ちます。 @sec:fnt-functor-categories |
| $\beta \ast \alpha$ | 2 つの自然な変換の水平方向の合成 | @sec:fnt-functor-categories |
| $\mathsf{Cat}$ |小圏と関手の圏 | @sec:fnt-cat |
