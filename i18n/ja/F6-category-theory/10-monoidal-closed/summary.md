---
title: 概要
---

- モノイダル圏には、オブジェクトと射の積 $A \otimes B$、単位オブジェクト $I$、および五角形と三角形 (@def:mcc-monoidal) を満たす自然同型写像 $\alpha$、$\lambda$、$\rho$ があります。セット、ベクトル空間、エンド関手、行列はインスタンスを与えます。
- コヒーレンス定理により、$\alpha$、$\lambda$、および $\rho$ から構築されたすべての図は交換可能です (@thm:mcc-coherence)。緩いモノイド関手は自然な $\varphi \colon F(A) \otimes F(B) \to F(A \otimes B)$ を持ち、自由ベクトル空間関手は強力です (@prop:mcc-free-strong)。
- 編み込みは２つの六角形を満たす自然同型$\sigma_{A, B} \colon A \otimes B \to B \otimes A$であり、$\sigma_{B, A} \sigma_{A, B} = 1$(@def:mcc-braided)のとき対称になります。段階的ベクトル空間では、符号規則はスワップ (@prop:mcc-graded-symmetric) ではない対称性です。
- モノイド オブジェクトには、射方程式 (@def:mcc-monoid-object) としてモノイドの法則を備えた $\mu \colon M \otimes M \to M$ と $\eta \colon I \to M$ があります。モノイド オブジェクトは、4 つのカテゴリ (@thm:mcc-monoid-objects) のモノイド、リング、代数、トポロジカル モノイド、およびエンド関手 (@thm:mcc-endofunctor-monads) のモナドです。
- 各 $- \otimes A$ に右随伴 $[A, -]$ (@def:mcc-closed) がある場合、モノイド カテゴリは閉じられます。ベクトル空間は $[V, W] = \operatorname{Hom}(V, W)$ (@thm:mcc-vect-closed) で閉じられます。
- デカルト閉カテゴリには、$B^A$ と $\operatorname{ev} \colon B^A \times A \to B$ (@def:mcc-cartesian-closed) の指数があります。セット、小カテゴリ、およびプレシーブはデカルト閉です (@thm:mcc-set-ccc、@thm:mcc-presheaf-ccc)。空間はそうではありません (@prop:mcc-top-not-ccc) が、局所的にコンパクトなハウスドルフ空間はべき乗可能です (@prop:mcc-exponential-law)。
- デカルト閉圏では、積は余積 (@prop:mcc-distributive) 上に分布します。したがって、ゼロ オブジェクトとゼロ以外のオブジェクトを持つカテゴリはデカルト閉ではありません。
- 単純に型付けされた $\lambda$ 計算の項は、転置として抽象化を伴う各デカルト閉圏の射であり (@eq:mcc-interpretation)、$\beta$ 規則と $\eta$ 規則が当てはまります (@prop:mcc-beta-eta)。これらの項は、自由デカルト閉カテゴリを形成します。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $A \otimes B$ | 2 つのオブジェクトまたはモノイダル圏の 2 つの射のモノイド積 | @sec:mcc-monoidal |
| $I$ |モノイダル圏の単位オブジェクト | @sec:mcc-monoidal |
| $\alpha_{A, B, C}$ |モノイド カテゴリのアソシエータ ($(A \otimes B) \otimes C$ から $A \otimes (B \otimes C)$) | |
| $\lambda_{A}$ |モノイダル圏の左ユニター、$I \otimes A$ から $A$ | |
| $\rho_{A}$ | $A \otimes I$ から $A$ までのモノイダル圏の右ユニタ | |
| $\sigma_{A, B}$ | $A \otimes B$ から $B \otimes A$ までの編組モノイド カテゴリの編組 | |
| $[A, B]$ |閉じたモノイダル圏の 2 つのオブジェクト $A$ と $B$ の内部変換 | |
| $B^{A}$ |デカルト閉圏における $A$ と $B$ の指数オブジェクト | |
| $\operatorname{ev}$ |内部ホムまたは指数オブジェクトの評価射 | @sec:mcc-closed |
