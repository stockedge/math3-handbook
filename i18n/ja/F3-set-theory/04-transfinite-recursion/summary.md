---
title: 概要
---

- 超有限帰納法は、整次の各点および各順順序数に対するステートメントを 1 つのステップから証明します。つまり、$\alpha$ 以下で成立する場合、$\alpha$ (@thm:tfr-induction) で成立します。このステップは、$0$、後続および制限 (@prop:tfr-induction-three) のケースに分かれます。 $\omega$ を渡すには、極限ケースが必要です。
- 空ではない各サブセットに最小限の要素 (@def:tfr-well-founded) がある場合、関係は十分に根拠があります。帰納法は、十分に根拠のある各関係 (@prop:tfr-well-founded-induction) に対して機能します。メンバーシップは財団によって各セットに十分に根拠があり、空でない各クラスには $\in$ 最小要素 (@prop:tfr-epsilon-well-founded) があります。
- 有限の十分に根拠のある関係の点のランクは、そこからの最長の下降チェーンの長さです。 @alg:tfr-rank は再帰によって計算し、サイクルを見つけます。
- クラス関数は式(@def:tfr-class-function)で与えられます。各クラス関数 $G$ には、$F(\alpha) = G(F \restriction \alpha)$ (@thm:tfr-recursion、@prop:tfr-recursion-unique) の順序数にクラス関数 $F$ が 1 つだけ存在します。証明は近似値を接着し、置換を使用して限界値で近似値を収集します。十分に根拠のある関係 (@thm:tfr-recursion-wf) についても同様です。
- 3 つのケースで再帰すると、$F(0)$、$F(\alpha)$ から $F(\alpha + 1)$、以前の値 (@prop:tfr-three-cases) から $F(\lambda)$ が得られます。例としては、関数の反復、$\alpha + \beta$ と $1 + \omega = \omega \ne \omega + 1$ の合計、およびステージ $V_\alpha$ があります。
- 通常の関数は厳密に増加し、限界値 (@def:tfr-normal) で継続します。 $f(\alpha) \ge \alpha$ があり、$\sup_n f^n(\alpha)$ は $\alpha$ (@thm:tfr-fixed-point) 以上の最小不動点です。 $\alpha \mapsto \omega + \alpha$ の最小不動点は $\omega^2$ です。
- 集合上の十分に根拠のある外延関係は、崩壊 $\pi(x) = \{\pi(y) : y \mathrel{R} x\}$ (@def:tfr-extensional、@thm:tfr-mostowski) により、正確に 1 つの推移集合上の $\in$ と同型です。秩序ある秩序の崩壊は、その秩序の種類です。 @alg:tfr-collapse は、アッカーマン コードとして有限関係の崩壊を計算します。
- Mathlib では、`WellFounded.fix` は十分に根拠のある関係に基づく再帰、`Ordinal.limitRecOn` は 3 つの場合の再帰、`Order.IsNormal` は通常の関数、`Ordinal.nfp` は次の不動点です。 Mathlib にはモストウスキー崩壊がありません。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\operatorname{pred}_{R}(x)$ |関係 $R$ | に基づく $x$ の先行者のセット。 |
| $\operatorname{rk}_{R}(x)$ |十分に根拠のある関係における $x$ のランク|
| $\pi$ |十分に根拠のある外延的関係のモストウスキー崩壊 | @sec:tfr-mostowski |
