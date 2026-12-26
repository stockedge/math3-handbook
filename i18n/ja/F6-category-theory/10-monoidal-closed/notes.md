---
title: 注意事項
---

## 歴史

ベナブーは 1963 年に乗算による圏を定義しました。同じ年にマクレーンは五角形と六角形を述べ、それらが他のすべての図 [@maclane1963natural] を暗示していることを証明しました。ケリーは 1964 年に、マクレーンの公理の一部が他の公理から引き継がれ、@def:mcc-monoidal の五角形と三角形が残されたことを示しました。

アイレンバーグとケリーは 1966 年に、内部ホムを 2 つの変数 [@eilenbergkelly1966] の関子として、閉じた圏を定義しました。ローヴェレは論理の基礎に随伴関手を置き、デカルト閉圏の指数関数を含意 [@lawvere1969] として読みました。ランベックは翌年、型付き $\lambda$ 微積分とデカルト閉圏が同じことを記述することを示し、スコットとの著書で [@lambek1986] の完全な説明が得られました。

## どこへ行くのか

ボリューム F14 は、モノイド カテゴリを開発します。ストリング ダイアグラム、モノイド オブジェクトとしてのホップ代数、組紐グループからの組紐、および強化されたカテゴリです。第 12 章では、空間の開集合に関するプレシーブに戻ります。ボリューム F10 では、閉じたデカルト座標であるトポーゼについて研究します。ボリューム A6 は、可換リング上の加群の閉じた構造、テンソルと Hom の付加を証明します。

パッケージ `monoidal` は、@alg:mcc-kronecker、@alg:mcc-pentagon、および @alg:mcc-curry を実装します。そのテストでは、$\mathbb{Q}^2 \otimes \mathbb{Q}^3$、次元 $1$、$2$、$2$、$3$ 上の五角形、および $4$ 要素のセットから $3$ のセットへの $81$ マップのスワップをチェックします。

## マスリブ

Mathlib [@mathlib2026] では、モノイド カテゴリはクラス `MonoidalCategory` であり、`tensorObj`、`tensorUnit`、`associator`、`leftUnitor`、`rightUnitor` があります。公理は `MonoidalCategory.pentagon` と `MonoidalCategory.triangle` です。コヒーレンス定理は自由モノイダル圏 `FreeMonoidalCategory` にあり、`FreeMonoidalCategory.subsingleton_hom` は 2 つの単語の間に射が最大 1 つあることを示しています。緩やかで強力なモノイド関手は、`Functor.LaxMonoidal` と `Functor.Monoidal` です。

編み込みと対称のカテゴリは `BraidedCategory` および `SymmetricCategory` です。モノイド オブジェクトは `MonObj`、@thm:mcc-endofunctor-monads は `Monad.monadMonEquiv` です。閉じたモノイド カテゴリは `MonoidalClosed` で、`ihom`、`ihom.adjunction`、`ihom.ev` があります。 @thm:mcc-vect-closed のベクトル空間は `ModuleCat.monoidalClosedHomEquiv` になります。

Mathlib には、デカルト閉圏に対する個別のクラスはありません。これは、積のモノイド構造である `CartesianMonoidalCategory` を `MonoidalClosed` とともに使用し、指数オブジェクトは `Closed` です。インスタンスは、`Cat.cartesianClosed`、`Type` の閉じた構造、および @thm:mcc-presheaf-ccc の `FunctorToTypes.monoidalClosed` です。分配率は`isMonoidalDistrib.of_symmetric_monoidal_closed`です。

## その他の書籍

[@maclane1998, Chapters VII and XI] は、モノイド カテゴリ、コヒーレンス、モノイド オブジェクト、および閉じたカテゴリを扱います。 [@lambek1986, Part I] は、型付き $\lambda$ 計算とデカルト閉カテゴリの等価性を証明します。
