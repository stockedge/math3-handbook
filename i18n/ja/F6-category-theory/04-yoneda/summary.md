---
title: 概要
---

- Cayley の定理によれば、群は左の乗算によって知られ、これらは右の乗算 (@thm:yon-cayley) と可換な全単射です。ポセットの要素は、そのダウンセット (@prop:yon-down-sets) によって知られます。米田補題はどのカテゴリでも同じステートメントです。
- $\mathcal{C}$ 上のプレシーフは関手 $\mathcal{C}^{\mathrm{op}} \to \mathsf{Set}$ (@def:yon-presheaf) であり、ホム関手 $\operatorname{Hom}(-, X)$ (@def:yon-representable) と自然に同型である場合に表現可能です。部分集合は $\{0, 1\}$ (@prop:yon-power-set) で表され、開集合はシェルピンスキー空間 (@prop:yon-sierpinski) で表され、可換環の単位は $\mathbb{Z}[x, x^{-1}]$ (@prop:yon-ring-units) で表されます。
- 米田補題: 自然変換 $\operatorname{Hom}(-, X) \Rightarrow F$ は、$\alpha \mapsto \alpha_X(1_X)$ による $F(X)$ の要素と逆 $x \mapsto (f \mapsto F(f)(x))$ で一致し、全単射は $X$ と $F$ (@thm:yon-lemma) で自然です。共変形式は関手 $\mathcal{C} \to \mathsf{Set}$ (@cor:yon-covariant) に当てはまります。
- 米田埋め込み $\mathsf{y} \colon \mathcal{C} \to [\mathcal{C}^{\mathrm{op}}, \mathsf{Set}]$ は完全に忠実です (@thm:yon-embedding)。したがって、$X \cong Y$ は、まさに $\operatorname{Hom}(-, X) \cong \operatorname{Hom}(-, Y)$ (@cor:yon-iso) のときであり、すべての小さなカテゴリは、プレシーブのカテゴリの完全なサブカテゴリに相当します。
- $F$ のユニバーサル要素は、$(A, a)$ と $a \in F(A)$ のペアであり、$F$ の各要素は、正確に 1 つの $f$ (@def:yon-universal-element) に対して $F(f)(a)$ になります。普遍的な要素は表現 (@prop:yon-universal) です。自由群、多項式環、分数体、商の環、テンソル積、積、および商空間は普遍要素 (@ex:yon-universal) であり、1 つの関手の 2 つの普遍要素はちょうど 1 つの同型によって同型です (@thm:yon-unique)。
- 要素のカテゴリ $\operatorname{el}(F)$ には、オブジェクト (@def:yon-elements) として $(X, x)$ と $x \in F(X)$ のペアがあります。その終端オブジェクトは $F$ のユニバーサル要素であるため、$\operatorname{el}(F)$ に終端オブジェクト (@thm:yon-elements) がある場合、$F$ は正確に表現可能です。グループアクションの場合、それはアクション groupoid です。
- 有限カテゴリでは、パッケージ `yoneda` はプリシーブをチェックし、検索によって自然変換をリストし、要素のカテゴリを構築し、そのテストはランダム グラフで @thm:yon-lemma と @thm:yon-elements をチェックします。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\operatorname{Nat}(F, G)$ |関手 $F$ から関手 $G$ への自然変換のセット | |
| $\mathsf{y}$ |カテゴリ $\mathcal{C}$ を $\mathcal{C}$ のプレシーブに埋め込む米田 | |
| $\mathord{\downarrow} x$ |ポーズセットの要素 $x$ のダウンセット、$y$ と $y \le x$ のセット | |
| $\operatorname{el}(F)$ |プレシーフの要素のカテゴリ $F$ | |
