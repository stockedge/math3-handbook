---
title: ベクトル空間、セット、ファンクターからのモノイド カテゴリ
---

3 つの係数の積には括弧が必要で、括弧を設定する 2 つの方法により 2 つの異なるセット (@fig:mnct-brackets) が得られます。全単射で括弧を移動し、その後は忘れます。いつ忘れても安全ですか？

::: figure fig:mnct-brackets {fig=f14-mnct-brackets width=0.9}
3 つのセットの積をツリーとして括弧に入れる 2 つの方法と、それらが要素に与える影響。左側では $x$ と $y$ が最初に結合され、右側では $y$ と $z$ が結合されます。アソシエーター $\alpha$ は $((x, y), z)$ を $(x, (y, z))$ に送信します。
:::

この巻では、オブジェクトを乗算できるカテゴリ (集合、ベクトル空間、群の表現、関手) を研究します。積は同型写像までしか結合せず、これらはデータの一部です。 F6 の定義では、五角形と三角形の 2 つの方程式が求められます。

2 つの方程式で十分ですか? @sec:mnct-unit はそれらから $\lambda_I = \rho_I$ を証明し、@sec:mnct-scalars は $I$ の準同型が可換であることを推定します。これは、なぜ線形写像 $K \to K$ が可換であるのか、そして恒等関手の自然準同型がなぜ可換であるのかを同時に説明します。

@sec:mnct-functors と @sec:mnct-equivalence は、関手、随伴ペア、および等価性によってモノイド カテゴリを比較します。 @sec:mnct-cocycle は、グループによって等級付けされたベクトル空間を取得し、アソシエーターにスカラーを乗算します。 2 つの要素を含むグループでは、積を変更しても除去されないという兆候がすでに表示されています。 Go プログラム `cocycle` は、五角形にそのようなスカラーがないかチェックします。

## 目標

この章を終えると、次のことができるようになります。

- アソシエータとユニット マップを 11 の例で書き留めます。
- 五角形と三角形から単位物体に関する方程式を証明します。
- モノイダル圏のスカラーが可換であることを証明します。
- 関手がlax、oplax、またはstrong monoidalであることを確認し、そのような関手を構成します。
- モノイド構造を付属物に沿って、および等価物に沿って移動します。
- 3 共環からモノイド カテゴリを構築し、そのアソシエータ内の記号を削除できないことを証明します。

## 前提条件

F6 から、 [[monoidal-category|monoidal category]] (@def:mcc-monoidal) と、 [[monoidal-functor|monoidal functor]] (@def:mcc-monoidal-functor)、 [[natural-transformation|naturaltransforms]] (@def:fnt-natural)、 [[adjunction|adjunctions]] の定義とその単位と係数 (@thm:adj-unit-counit) が必要になります。 [[カテゴリの等価性|等価性]] (@thm:eqv-criterion)。この例では、ベクトル空間の [[tensor-product|tensor product]] (@thm:tp-universal)、[[tensor-product-modules|モジュールのテンソル積]] (@thm:tnsm-universal)、[[bimodule|bimodules]] (@def:lmod-bimodule)、および [[group-representation|representations]] (@def:rgal-representation) を使用します。
