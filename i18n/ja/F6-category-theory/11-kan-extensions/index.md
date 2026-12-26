---
title: カン拡張
---

$H$ をグループ $G$ のサブグループとする。 $H$ の外側の要素を忘れると、各 $G$ セットは $H$ セットになります。逆の方向では、$H$ セット $X$ は 2 つの $G$ セット、つまり誘導 $G$ セット $G \times_H X$ と共誘導 $G$ セット $\operatorname{Hom}_H(G, X)$ を与えます。それらは、$H$ に対する制限の左側と右側に隣接しています。関手の言語では、$G$ セットは関手 $\mathsf{B}G \to \mathsf{Set}$ であり、制限は $\mathsf{B}H \to \mathsf{B}G$ を含む合成です。

@fig:kan-induced は、$S_3$ の次数 $2$ のサブグループに対して誘導された $G$ セットを示します。

::: figure fig:kan-induced {fig=f6-kan-induced width=0.95}
誘導された $S_3$ セット $G \times_H X$ は、$H = \{e, s\}$ と $s = (1\,2)$、および $X = \{0, 1\}$ と $s$ がスワップとして機能します。左: $12$ ペアは $(g, x)$ で、各 $g \in S_3$ に 1 つの列と左剰余類 $g H$ の列がそれぞれ並んでいます。セグメントは、1 つのクラスの 2 つのペア $(g s, x)$ と $(g, s \cdot x)$ を結合します。右: $3$ ブロック内の $6$ クラス $[g, x]$ (剰余類 $g H$ ごとに 1 つ)、および各ブロックを次のブロックに移動する $t = (1\,2\,3)$ のアクション。プログラムは、それぞれ $2$ ペアの $6$ クラス、つまり $|G \times_H X| = [G : H] \, |X| = 3 \cdot 2$ を見つけます。 $X$ 上の $H$ の簡単なアクションでは、$2$ 軌道で $6$ クラスが見つかります。
:::

Kan 拡張はこの構造を一般化します。 $K \colon \mathcal{C} \to \mathcal{D}$ と $F \colon \mathcal{C} \to \mathcal{E}$ を関手とします。左側の Kan 拡張 $\operatorname{Lan}_K F$ は、変換 $F \Rightarrow (\operatorname{Lan}_K F) \circ K$ を伴う関手 $\mathcal{D} \to \mathcal{E}$ であり、このようなすべてのペア間で普遍的であり、右側の Kan 拡張 $\operatorname{Ran}_K F$ は双対です。限界、極限、随伴関手、米田補題はすべてインスタンスであるため、Mac Lane はすべての概念は Kan の拡張であると書きました。

この章では、カンマ カテゴリに対する点単位の式によって Kan 拡張を計算します。各プレシーブを表現可能なプレシーブの限界として書き込み、ヨネダ埋め込みに沿って関手を拡張し、神経と幾何学的実現を与えます。 Coend は式にもう 1 つの形式を与えます。

Go パッケージ `kan` は、カンマ カテゴリ、有限セットへの関手の Kan 拡張、および誘導 $G$ セットを計算し、ユニバーサル プロパティをチェックします。

## 目標

この章を終えると、次のことができるようになります。

- $H$ セットの誘導および共誘導 $G$ セットを構築し、それらの要素をカウントします。
- 左と右の Kan 拡張を定義し、それらが関子に沿った制限に隣接していることを示します。
- カンマ カテゴリに対するポイント単位の式によって Kan 拡張を計算します。
- 随伴関手、コリミット、極限、および表現可能な関手は Kan 拡張であることを示します。
- 表現可能なものの限界としてプレシーフを書き、米田埋め込みに沿って関手を拡張します。
- エンドとコエンドを定義し、自然な変換をエンドとして記述します。
- プログラムを使用して有限カテゴリ間の関手の Kan 拡張を計算します。

## 前提条件

この章では、A3 (@def:act-action、@def:cos-left-coset、@def:cos-index) の [[group-action|group events]] と [[coset|cosets]] を使用し、関手としてのアクション (@prop:fnt-actions) を使用します。 [[functor-category|functorcategories]] とウィスカリング (@def:fnt-functor-category、@def:fnt-horizontal)、および [[categorical-colimit|colimits]] と制限 (@def:lim-limit、@prop:lim-set、@thm:lim-pointwise) を使用します。ユニバーサル矢印 (@def:adj-adjunction、@thm:adj-universal-arrows) で [[adjunction|adjunctions]] を使用します。 [[comma-category|comma category]] (@def:aft-comma)、[[yoneda-lemma|Yoneda lemma]] (@thm:yon-lemma)、および [[category-of-elements|要素のカテゴリ]] (@def:yon-elements) も使用します。
