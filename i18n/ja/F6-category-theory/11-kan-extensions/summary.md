---
title: 概要
---

- $G$ のサブグループ $H$ の場合、$G$ セットの $H$ セットへの制限には、左随伴 $X \mapsto G \times_H X$ と右随伴 $X \mapsto \operatorname{Hom}_H(G, X)$ (@thm:kan-induced) があります。 $[G : H] \, |X|$ 要素と $|X|^{[G : H]}$ 要素 (@prop:kan-counts) があります。
- $K$ に沿った $F$ の左 Kan 拡張は、ユニバーサル変換 $\eta \colon F \Rightarrow (\operatorname{Lan}_K F) K$ (@def:kan-left) を持つ関手 $\operatorname{Lan}_K F$ であり、右 Kan 拡張はデュアル (@def:kan-right) です。それらがすべての $F$ に存在する場合、それらは制限 $K^\ast$ (@thm:kan-adjoint) の左および右の随伴になります。
- コリミットと制限は、$\mathsf{1}$ (@prop:kan-limits) への関手に沿った Kan 拡張であり、誘導された $G$ セットは、$\mathsf{B}H \to \mathsf{B}G$ に沿った Kan 拡張です。
- ポイントごとの式は、カンマ カテゴリ $(K \downarrow d)$ の限界として $(\operatorname{Lan}_K F)(d)$ を計算し、$(d \downarrow K)$ (@thm:kan-pointwise) の限界として $(\operatorname{Ran}_K F)(d)$ を計算します。したがって、共完全圏への Kan 拡張は、小さな圏から局所的に小さな圏までの関手に従って存在し、$\eta$ は完全に忠実な $K$ に沿った同型写像です。
- $F \dashv G$ の場合、$G \cong \operatorname{Lan}_F 1$ および $F \cong \operatorname{Ran}_G 1$ (@thm:kan-adjoints)、および左随伴は左 Kan 拡張 (@prop:kan-preserve) を保持します。
- 各プレシーフは、その要素のカテゴリ (@thm:kan-density) にわたる表現可能な $\mathsf{y}(c)$ の限界です。小圏から余完全圏への関手 $F$ は、$\mathsf{y}$ に沿って左随伴物まで拡張されます。これは、コリミットを保持する唯一の拡張です (@thm:kan-yoneda-extension)。
- コエンド $\int^{c} H(c, c)$ はユニバーサル カウエッジ (@def:kan-coend) です。群の共役クラスと平衡積 $A \times_H X$ は共終端、$\operatorname{Nat}(F, G)$ は終端 (@prop:kan-end-nat)、点単位の式は共終端 (@prop:kan-coend-formula) です。
- パッケージ `kan` は、有限のカテゴリおよびグループ (@alg:kan-lan、@alg:kan-ran) の Lan、Ran、および誘導 $G$ セットを計算します。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $G \times_H X$ | $H$ セット $X$ の誘導された $G$ セット、$(g, x)$ から $(g h, x) \sim (g, h x)$ までのペア | @sec:kan-induced |
| $\operatorname{Hom}_H(G, X)$ | $H$ セット $X$ の共誘導 $G$ セット、$\varphi(h g) = h \varphi(g)$ を使用して $\varphi$ を $G$ から $X$ にマップします。 @sec:kan-induced |
| $\operatorname{Lan}_{K} F$ |関手 $K$ に沿った関手 $F$ の左 Kan 拡張 | |
| $\operatorname{Ran}_{K} F$ |関手 $K$ に沿った関手 $F$ の右 Kan 拡張 | |
| $K^\ast$ |関手 $K$、関手 カテゴリ間の関手 $S \mapsto S K$ に沿った制限 | |
| $(K \downarrow d)$ | $(c, a)$ と $a$ のペアのカンマ カテゴリ $K(c)$ から $d$ への射 | @sec:kan-pointwise |
| $(d \downarrow K)$ | $(c, a)$ と $a$ のペアのカンマ カテゴリ $d$ から $K(c)$ への射 | @sec:kan-pointwise |
| $\int^{c} H(c, c)$ | $\mathcal{C}$ と $\mathcal{C}$ の逆の積に対する関手 $H$ の余端 | |
| $\int_{c} H(c, c)$ | $\mathcal{C}$ と $\mathcal{C}$ の逆の積の関手 $H$ の終わり | |
