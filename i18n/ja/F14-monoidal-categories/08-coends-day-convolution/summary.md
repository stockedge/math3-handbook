---
title: 概要
---

- 最後は製品（@prop:cody-existence）のイコライザーです。ホム関手は、最初の共終端を終端に変換し (@prop:cody-hom)、2 つの終端または 2 つの共終端を交換できます (@thm:cody-fubini)。
- coend の下のホム関手は削除できます: $\int^x \mathcal{C}(x, a) \times F(x) \cong F(a)$ (@thm:cody-co-yoneda)。このルールでは、左の Kan 拡張は coend (@prop:cody-kan) になります。
- プレシーフと関手のテンソル積は、$w f \otimes x = w \otimes f x$ (@def:cody-tensor) に従います。これは、ホム関手 (@prop:cody-tensor-hom) に隣接して残されます。 $\operatorname{Hom}_K(V, V)$ の coend は $K$ で、トレースはユニバーサル マップ (@prop:cody-trace) になります。
- プロファクターは、中間カテゴリ (@def:cody-profunctor、@prop:cody-composition) の共通エンドによって構成されます。関手は、プロ関手の随伴ペア (@prop:cody-representable) を与えます。
- Karoubi エンベロープは、冪等ごとにイメージを追加し、このプロパティ (@thm:cody-karoubi) で共通です。小さいカテゴリのすべての冪等は、$\mathsf{1}$ の識別子として右随伴を持つ各プレシーフが表現可能である場合 (@prop:cody-cauchy) に正確に分割されます。
- Day 畳み込みは、小さなモノイダル圏の関手を閉じたモノイダル圏 (@thm:cody-day) にします。そのモノイドは緩いモノイド関手 (@thm:cody-day-monoids) です。種の場合、セットを 2 つの部分 (@prop:cody-species) に分割します。
- モノイド関手 $\mathcal{A} \to \mathcal{E}$ は、拡張がコリミットを維持する場合 (@thm:cody-day-universal)、同型まで一方向で $\mathcal{A}$ のプレシーブまで拡張します。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\int_c T(c, c)$、$\int^c T(c, c)$ | $T$ の終わりと終わり | |
| $S \cdot E$ | $E$ のコピーの余積 (集合 $S$ | の各要素に 1 つずつ) |
| $W \otimes_{\mathcal{C}} F$ |プレシーフ $W$ と関手 $F$ のテンソル積 | |
| $Q \circ P$ | 2 つの正関関数の合成 | @sec:cody-profunctors |
| $H_{\mathcal{A}}$ | $\mathcal{A}$ の単位指数、そのホム関手 | |
| $F_*$ |関手 $F$ のプロ関手 $(b, a) \mapsto \mathcal{B}(b, F(a))$ | |
| $F^*$ |関手 $F$ のプロ関手 $(a, b) \mapsto \mathcal{B}(F(a), b)$ | |
| $\operatorname{Kar}(\mathcal{C})$ | $\mathcal{C}$ のカルービ エンベロープ | |
| $\mathcal{C}^{\oplus}$ |射として行列をもつ、$\mathcal{C}$ のオブジェクトの有限シーケンスの範疇 | |
| $F * G$ | $F$ と $G$ の日の畳み込み | |
| $x * y$ | $x \in F(a)$ および $y \in G(b)$ に属する $F * G$ のジェネレーター | |
| $J$ |今日のユニット $\mathcal{A}(I, -)$ コンボリューション | |
| $\widehat{F}$ |モノイド関手 $F$ のプリシーブへの拡張 | |
