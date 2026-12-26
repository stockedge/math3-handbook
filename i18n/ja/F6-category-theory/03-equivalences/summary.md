---
title: 概要
---

- カテゴリの同型は、$G \circ F = 1$ および $F \circ G = 1$ (@def:eqv-isomorphism) のように、関手 $G$ を伴う関手 $F$ です。これは、オブジェクトの全単射で完全に忠実な関手 (@prop:eqv-iso-bijective) と同じです。カテゴリ $\mathsf{Ab}$ と $\mathsf{Mod}_{\mathbb{Z}}$ は同型 (@prop:eqv-ab-zmod) ですが、$\mathrm{Mat}_K$ と $\mathsf{FinVect}_K$ は同型ではありません (@prop:eqv-mat-not-iso)。
- カテゴリの等価性では、方程式 (@def:eqv-equivalence) の代わりに自然同型 $\eta \colon 1 \Rightarrow G \circ F$ および $\varepsilon \colon F \circ G \Rightarrow 1$ が必要です。 $n$ 要素を持つセットのグループイドは、$\mathsf{B}S_n$ (@ex:eqv-bijections)、$\mathrm{Mat}_K \simeq \mathsf{FinVect}_K$ (@thm:eqv-mat-vect) に相当し、プレオーダーはそのクラスのポセット (@ex:eqv-preorder) に相当します。カテゴリの等価性は帰納的、対称的、推移的です (@prop:eqv-inverse、@prop:eqv-compose)。
- 関手が完全に忠実であり、ターゲットの各オブジェクトがイメージ (@thm:eqv-criterion) と同型である場合、関手は等価性の一部となります。逆行列は選択によって構築され、自然な同型写像に至るまで一意です。
- スケルトン カテゴリには 2 つの異なる同形オブジェクトはなく、カテゴリのスケルトンは、同形オブジェクトのすべてのクラスを満たすスケルトンの完全なサブカテゴリです (@def:eqv-skeleton)。すべてのカテゴリは 1 つのスケルトンに相当し、1 つのカテゴリの 2 つのスケルトンは同形です (@thm:eqv-skeleton)。
- 二重等価性は等価性 $\mathcal{C}^{\mathrm{op}} \simeq \mathcal{D}$ (@def:eqv-dual) です。双対空間は $\mathsf{FinVect}_K^{\mathrm{op}} \simeq \mathsf{FinVect}_K$ (@thm:eqv-dual-vect) を与え、逆イメージを使用したべき乗セットは $\mathsf{FinSet}^{\mathrm{op}} \simeq \mathsf{FinBool}$ (@thm:eqv-boolean) を与え、文字グループは有限アーベル群をそれ自身に対して双対にします (@prop:eqv-finite-abelian)。
- 同値性は、同型、単型性、準同型、および初期オブジェクトと終端オブジェクト (@prop:eqv-preserves) を維持および反映します。オブジェクトの数は保持されません。圏論の優れた概念は、等価性が保たれる概念です。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\mathcal{C} \cong \mathcal{D}$ | 2 つのカテゴリ $\mathcal{C}$ と $\mathcal{D}$ は同型です | |
| $\mathcal{C} \simeq \mathcal{D}$ | 2 つのカテゴリ $\mathcal{C}$ と $\mathcal{D}$ は同等です。 |
| $\mathsf{FinVect}_K$ |フィールド $K$ 上の有限次元のベクトル空間のカテゴリと線形マップ | |
| $\mathsf{FinBool}$ |有限ブール代数の範疇とその準同型 | @sec:eqv-duality |
