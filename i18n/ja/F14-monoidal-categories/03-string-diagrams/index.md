---
title: ストリング図とそれが正しい理由
---

射 $f \colon A \to A'$ をボックスとして描き、その上にストランド $A$ があり、その下にストランド $A'$ があります。 2 番目のボックス $g \colon B \to B'$ を $f$ の右側に配置します。 @fig:strd-interchange には、このペアの写真が 3 枚掲載されています。

::: figure fig:strd-interchange {fig=f14-strd-interchange width=0.95}
2 つのボックスを並べて、上から下に読んでください。左: $f$ の方が高いため、$f$ が最初になります。中央: $g$ が最初に来ます。右: ボックスの高さは同じで、順序は表示されません。 3 つの写真はすべて $f \otimes g$ を表します。
:::

左の図は式 $(1_{A'} \otimes g) \circ (f \otimes 1_B)$、中央の図は $(f \otimes 1_{B'}) \circ (1_A \otimes g)$ です。交換法によれば、両方とも $f \otimes g$ に等しくなります。長い計算の多くのステップでは、括弧、単位、および部分の順序が変更されるだけです。画像には表示されないため、これらの手順は省略されます。

図面は証拠になりますか？この章では定理で答えます。画像はレイヤーのリストとして記録され、そのリスト上の 1 つの手が交換法則を表します。 @sec:strd-value は、ソースとターゲットの括弧が選択されると、各ピクチャが正確に 1 つの値を持ち、移動によって一般に成立するすべての方程式が見つかることを証明します。この後、一連の写真が証拠となり、残りの巻にはこのように多くの証拠が書かれます。

## 目標

この章を終えると、次のことができるようになります。

- レイヤーのリストとして絵を書き、数式の絵を描きます。
- 隣接する 2 つの層を交換できるかどうかを言葉で決定します。
- 移動を法とするダイアグラムがボックス上の自由厳密モノイド カテゴリを形成することを証明します。
- 厳密ではないモノイド カテゴリ内の画像の値を計算します。
- 一連の絵によって方程式を証明します。たとえば、付加物のモナドの法則などです。

## 前提条件

F6 の [[monoidal-category|monoidalcategories]] (@def:mcc-monoidal)、strict [[monoidal-functor|monoidal functors]] (@def:mcc-monoidal-functor)、および [[monoid-object|monoidobjects]] (@def:mcc-monoid-object) が必要です。第 1 章ではスカラー (@cor:mnct-scalars) とその 2 つのアクション (@prop:mnct-two-actions)、第 2 章では括弧で囲まれた単語 (@def:mlch-word) と [[coherence-theorem|coherence theorem]] (@thm:mlch-coherence) が必要になります。 @sec:strd-functors は [[付加|付加]] (@def:adj-adjunction) および [[モナド|モナド]] (@def:mnd-monad) を使用します。
