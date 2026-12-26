---
title: モノイダルおよびデカルト閉圏
---

集合の積は数値の積のように動作します。集合 $(A \times B) \times C$ と $A \times (B \times C)$ は等しくありませんが、$((a, b), c) \mapsto (a, (b, c))$ はそれらの間の全単射であり、1 点集合は全単射までの単位です。モノイド範疇は結合的なオブジェクトの積を持ち、五角形と三角形を満たす与えられた同型写像までの単位を持ちます。数値のべき乗にも一致があります。マップ $f \colon X \times Y \to Z$ は、値がマップ (@fig:mcc-curry) であるマップ $\hat{f} \colon X \to Z^Y$ と同じです。

::: figure fig:mcc-curry {fig=f6-mcc-curry width=0.9}
$X = \{0, 1\}$、$Y = \{0, 1\}$、および $Z = \{0, 1, 2\}$ の 2 つの変数とそのカリー形式のマップ (2 つのテーブル)。左: マップ $f \colon X \times Y \to Z$ のテーブル。4 つのペア $(x, y)$ のそれぞれに 1 行が含まれています。右: カレー化されたマップ $\hat{f} \colon X \to Z^Y$ のテーブル。$x$ ごとに 1 行あります。各エントリはマップ $Y \to Z$ で、$0$ と $1$ の値のペアとして書き込まれます。プログラムは、カリー化が $3^4 = 81$ マップ $X \times Y \to Z$ から $9^2 = 81$ マップ $X \to Z^Y$ への全単射であること、およびアンカリー化がその逆であることをチェックします。
:::

各関手 $- \times A$ が右随伴を持つ有限積を持つ圏は、閉デカルトです。集合、小カテゴリ、プレシーブはデカルト閉空間ですが、位相空間は閉空間ではありません。閉じたモノイダル圏は $- \otimes A$ にも同じことを要求し、テンソル積を持つベクトル空間が主なインスタンスになります。

この章では、モノイド カテゴリを定義し、マクレーンのコヒーレンス定理、つまりアソシエーターとユニテーターから構築されたすべての図が可換であることを述べています。編み込みにより、自然な同形性 $A \otimes B \to B \otimes A$ が追加されます。モノイドオブジェクトはモノイダル圏内のモノイドであり、第 8 章のモナドもモノイドオブジェクトです。この章は単純に型付けされた $\lambda$ 計算で終わります。その項はデカルト閉圏の射です。

Go パッケージ `monoidal` は、クロネッカー積を計算し、符号付き置換行列を使用して五角形と六角形をチェックし、有限集合のマップをカレーリします。

## 目標

この章を終えると、次のことができるようになります。

- モノイダル圏を定義し、集合、ベクトル空間、エンド関手、モノイドの構造を与えます。
- コヒーレンス定理を述べ、緩やかで強力なモノイド関数を定義します。
- 編組および対称モノイド カテゴリを定義し、段階的なベクトル空間に符号規則を与えます。
- モノイド オブジェクトを定義し、それらを 5 つのモノイド カテゴリで識別します。
- 閉じたモノイダルおよびデカルトの閉じた圏を定義し、ベクトル空間、集合、プレシーブが閉じていることを証明します。
- 位相空間がデカルト閉空間ではないことを証明する。
- 型付けされた $\lambda$ 項をデカルト閉圏の射として読み取ります。

## 前提条件

この章では、[[functor-category|functorcategories]] と水平合成 (@def:fnt-functor-category、@def:fnt-horizontal)、[[natural-isomorphism|natural isomorphisms]] (@def:fnt-natural-iso)、[[categorical-product|products]] (@def:lim-product)、および [[adjunction|adjunctions]] (@def:adj-adjunction) とその指数インスタンス (@prop:adj-exponential) を使用します。 [[yoneda-lemma|Yoneda lemma]] (@thm:yon-lemma) および [[monad|monads]​​] (@def:mnd-monad) を使用します。インスタンスは、A2 (@thm:tp-universal) の [[tensor-product|tensor product]] および G1 (@thm:fsp-exponential-law) の [[evaluation-map|evaluation map]] から取得されます。
