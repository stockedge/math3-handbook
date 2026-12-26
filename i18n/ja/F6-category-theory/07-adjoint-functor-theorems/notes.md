---
title: 注意事項
---

## 歴史

Kan は 1958 年 [@kan1958] で随伴関数を定義し、対角関数の随伴関数として極限と限界を説明しました。逆の質問、つまり極限を保存する関手に随伴項がある場合については、フレイドがアーベル圏に関する著書 [@freyd1964] で答えています。 Freyd は、解集合条件を使用した一般随伴関手定理と共分離集合を使用した特殊定理を証明し、それらを使用して多くのカテゴリの自由オブジェクトを一度に構築しました。 @thm:aft-freyd-preorder も彼のものです。これは、ソリューション セット条件が正しい形式の条件であることを示しています。つまり、予約注文を除いて、完全なカテゴリを小さくすることはできません。

同年、ガイフマンとヘイルズは、完全なブール代数が可算集合 [@gaifman1964; @hales1964] 上に自由オブジェクトを持たないことを独立して証明しました。彼らの結果は、極限を保持し、左随伴項を持たない最初の自然関手の 1 つを与えます。 @thm:aft-gaifman-hales の後の証明では集合論から強制法する方法が使用されており、それらはより短くなります。

## どこへ行くのか

第 8 章は付属語から始まり、右側の付属語のコドメインにモナドを構築します。この章の定理を使用すると、極限を保持し、サイズの限界を満たす代数の各忘却関手はモナドを与えます。自由群の場合、このモナドの代数は群です。第 12 章では、プレシーフの束を反射として構築し、インクルージョンのもう 1 つの左隣接要素とします。

パッケージ `aft` は、@alg:aft-poset によって有限格子間のマップの左随伴を計算し、@alg:aft-initial によって弱い初期セットからの初期オブジェクトを計算し、@alg:aft-solution-set によって有限グループへのマップの解セットを計算します。そのテストでは、$3$ 点上のすべての $29$ トポロジの閉包、パッケージ `galois` に対する小さな格子間のランダムな単調マップ、および 1 つまたは 2 つの要素が生成する $S_3$ および $S_4$ のサブグループをチェックします。

## マスリブ

Mathlib [@mathlib2026] では、@def:aft-solution-set の解セット条件は `CategoryTheory.SolutionSetCondition` で、パラメーターであるユニバース `w` にインデックスがセットされます。この定理には、$\mathcal{D}$ のサイズ `w` の制限と、`w` の小さなホムセットが必要です。 @thm:aft-general は `isRightAdjoint_of_preservesLimits_of_solutionSetCondition` で、その逆は `solutionSetCondition_of_isRightAdjoint` です。カンマ カテゴリ $(X \downarrow G)$ は `CategoryTheory.StructuredArrow X G` であり、証明は `isRightAdjointOfStructuredArrowInitials` を経由して @lem:aft-comma-initial になります。 @thm:aft-initial は、セットから 1 つのオブジェクトへの 2 つの補題 `has_weakly_initial_of_weakly_initial_set_and_hasProducts` と、1 つのオブジェクトから初期オブジェクトへの `hasInitial_of_weakly_initial_and_hasWideEqualizers` です。サブオブジェクトは `CategoryTheory.Subobject`、強力なカテゴリはクラス `CategoryTheory.WellPowered`、共分離セットは `CategoryTheory.ObjectProperty.IsCoseparating` です。 @thm:aft-specialは`isRightAdjoint_of_preservesLimits_of_isCoseparating`、@exr:aft-cocompleteは`hasColimits_of_hasLimits_of_isCoseparating`です。付属の `stoneCechAdjunction` は型からストーニアン空間、極限的に切り離されたコンパクト ハウスドルフ空間、そしてコンパクト ハウスドルフ空間への空間の反映は `topToCompHaus` になります。

## その他の書籍

[@maclane1998, Chapter V] は、@thm:aft-general および @thm:aft-special と同じ手順で一般および特殊随伴関手の定理を証明し、表現可能性の定理を扱います。 [@riehl2016, Chapter 4] では、多くの例を示して定理を説明します。 [@leinster2014, Chapter 6] は、随伴関数、表現可能な関手および極限の相互作用を扱い、一般定理を述べま​​す。
