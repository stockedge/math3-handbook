---
title: 注意事項
---

## 歴史

マクレーンは 1963 年に、五角形と [@maclane1963natural] 単位の方程式の長いリストを使用して、連想積を使用してカテゴリを定義しました。 1 年後、ケリーはリストの一部が残りの [@kelly1964] から続くことを示しました。アイレンバーグとケリーは、閉じた範疇 [@eilenbergkelly1966] に関する論文の中で、モノイド関手と変換の定義を示しました。

2 つの積に関する議論は、一般カテゴリ [@eckmannhilton1962] の乗算を持つオブジェクトに関するエックマンとヒルトンの論文に登場します。彼らはトポロジーの例を念頭に置いていました (@exr:mnct-topological-group)。ケリーは 1974 年に [@kelly1974] という構造を持つ圏間の随伴関手について研究しました。 @thm:mnct-adjoint is the case of monoidal categories.

方程式 @eq:mnct-cocycle はモノイダル圏よりも古いものです。アイレンバーグとマクレーンは、[@eilenbergmaclane1947] 群のコホモロジーに関する研究の中でそれを書きました。コサイクルを備えた傾斜スペースは、Etingof、Gelaki、Nikshych、Ostrik [@etingof2015, Chapter 2] の本の標準的な例です。

## どこへ行くのか

第 2 章では、写像 $\alpha$、$\lambda$、$\rho$ の各形式図が可換であること、および各モノイド カテゴリが厳密なカテゴリと同等であることを証明します。 Chapter 3 draws the morphisms as pictures.第 5 章では、共用自転車のあるどの傾斜スペースに編組があるかを尋ねます。第 10 章では、グループをカテゴリ $\operatorname{Rep}_K(G)$ からその忘却関手とともに $\mathsf{Vect}_K$ に回復します。

A10 には群のコホモロジーに関する章があり、すべての次数の巡回群に対してこれらの群を計算します。 $3$ の度合いでは、結果は @exr:mnct-cyclic-classes と一致します。

## マスリブ

Mathlib [@mathlib2026] では、モノイド カテゴリは `MonoidalCategory` のインスタンスです。ユニット オブジェクトは `𝟙_ C`、アソシエータは `α_ X Y Z`、ユニット マップは `λ_ X` および `ρ_ X` です。 The lemma `unitors_equal` is @eq:mnct-kelly-unit.

関手 `F` の構造はクラス `F.LaxMonoidal`、`F.OplaxMonoidal`、`F.Monoidal` であり、`NatTrans.IsMonoidal` は変換が単値であることを示します。付属の場合、`Adjunction.rightAdjointLaxMonoidal` は、@thm:mnct-adjoint のパート 1 と同様に、右側の付属に緩い構造を与えます。同等の @prop:mnct-transport のトランスポートは `Monoidal.transport` です。 @thm:mnct-eckmann-hilton の引数は、名前空間 `EckmannHilton` にあります。

## その他の書籍

[@maclane1998, Chapter VII] はモノイダル圏を導入し、コヒーレンス定理を証明します。そこで $\alpha$ は反対方向、$a \otimes (b \otimes c)$ から $(a \otimes b) \otimes c$ に進みます。 [@etingof2015, Chapter 2] は、主な例の 1 つとして段階空間と共循環を使用して、モノイド カテゴリ、関手、変換を扱います。その本ではユニットの定義が異なります。ユニットは同型 $1 \otimes 1 \to 1$ を持つオブジェクト $1$ であり、関手 $1 \otimes -$ と $- \otimes 1$ が同値になります。
