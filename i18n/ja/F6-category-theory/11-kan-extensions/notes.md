---
title: 注意事項
---

## 歴史

Kan は、随伴関手に関する 1958 年の論文の中で、@sec:kan-pointwise [@kan1958] など、現在ではカンマ カテゴリと呼ばれるカテゴリの制限によって、彼の名を冠した拡張機能を構築しました。フロベニウスの誘導表現は古いインスタンスであり、@sec:kan-induced は $G$ セットの類似物を提供します。

Gabriel と Ulmer は、ローカルで提示可能なカテゴリ [@gabrielulmer1971] に関する著書の中で Kan 拡張と密関手を研究しました。 @sec:kan-density の密度定理はそのツールの 1 つです。 Mac Lane は、著書の Kan 拡張に関する章の終章「すべての概念は Kan 拡張である」を付け、@sec:kan-adjoints [@maclane1998, Section X.7] のリストを示しました。

## どこへ行くのか

第 12 章では、位相空間上のプレシーブとシーブを研究します。米田埋め込みに沿った拡張により、単純な集合の幾何学的実現が得られます。 $[n]$ をカテゴリとしてチェーン $[n]$ に送信する関手の場合、拡張子の右随伴はカテゴリの神経であり、G5 はこれらの単純なメソッドを開発します。ボリューム A6 は、共終点であるモジュールのテンソル積を扱います。

パッケージ `kan` は @sec:kan-compute のアルゴリズムを実装しており、そのテストは小さなカテゴリとグループに関するこの章の結果をチェックします。

## マスリブ

Mathlib [@mathlib2026] では、`L` に沿った `F` の左 Kan 拡張は `Functor.LeftExtension` であり、`Functor.IsLeftKanExtension` はそれが普遍的であると言っています。選択された拡張子は `Functor.leftKanExtension` でユニットは `Functor.leftKanExtensionUnit` で、デュアルは `Functor.RightExtension`、`Functor.IsRightKanExtension`、および `Functor.rightKanExtension` です。関手 `Functor.lan` および `Functor.ran` は、@thm:kan-adjoint から `Functor.lanAdjunction` および `Functor.ranAdjunction` を与えます。

オブジェクト上のカンマ カテゴリは、`CostructuredArrow` および `StructuredArrow` です。 @def:kan-pointwise の点単位の拡張は、`Functor.LeftExtension.IsPointwiseLeftKanExtension` および `Functor.HasPointwiseLeftKanExtension` です。式 @eq:kan-pointwise は `Functor.leftKanExtensionObjIsoColimit` で、@prop:kan-preserve は `Functor.PreservesLeftKanExtension` を使用します。

密度定理は `Functor.Elements.isColimitYonedaCocone` であり、`denseAtYoneda` はそれをカンマ圏で記述します。 @thm:kan-yoneda-extensionの付加物は`Presheaf.restrictedULiftYonedaAdjunction`です。エンドとコエンドは `Limits.end_` と `Limits.coend`、`Limits.Wedge` と `Limits.Cowedge` です。神経は`nerve`で、`nerveAdjunction`は`nerveFunctor`を右随伴にします。

## その他の書籍

[@maclane1998, Chapter X] は、Kan 拡張、共終点、点ごとの公式、密度を扱います。 [@riehl2016, Chapter 6] は点ごとの公式を証明し、トポロジーからの多くの例とともに Kan 拡張である概念をリストします。
