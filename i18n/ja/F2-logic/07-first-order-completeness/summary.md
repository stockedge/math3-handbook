---
title: 概要
---

- ゲーデルの完全性定理によれば、$T \models \varphi$ は $T \vdash \varphi$ (@thm:henk-completeness) を意味します。これは、モデル存在定理と同等です。つまり、それぞれの一貫した理論にはモデルがあります (@thm:henk-model-existence)。健全性では、$\vdash$ と $\models$ は同じ関係 (@cor:henk-strong-completeness) です。
- 証明には 4 つのステップ (@fig:henk-plan) があります: 証人、最大一貫理論、項モデル、および真理の補題です。
- 各文 $\exists x \, \varphi$ は、段階 $\mathcal{L} \subseteq \mathcal{L}_1 \subseteq \mathcal{L}_2 \subseteq \cdots$ (@def:henk-witness) で、新しい定数 $c$ と証人公理 $\exists x \, \varphi \to \varphi[c/x]$ を取得します。新しい定数は変数 (@lem:henk-new-constant) として機能します。したがって、証人公理は理論の一貫性を保ち、$\mathcal{L}$ (@thm:henk-witness-conservative) の新しい文がないことを証明します。
- 第 4 章のリンデンバウムの補題を $\mathcal{L}^{+}$ の文のリストに適用すると、最大一貫性のあるヘンキン理論 $T^{*}$ (@thm:henk-lindenbaum) が得られます。インスタンス $\varphi[t/x]$ (@prop:henk-maximal-properties) が含まれる場合、正確に $\exists x \, \varphi$ が含まれます。
- 項モデルは、要素として証明可能な等式を法とする閉項を持ちます (@def:henk-term-model)。等価性のルールにより、それが明確に定義され、理論によって導出されたときに正確にアトミック センテンスが真になります (@prop:henk-well-defined)。
- 真実の補題は、$T^{*}$ の項モデルが $T^{*}$ (@thm:henk-truth-lemma) の文を正確に満たすことを示しています。それは、$\exists$ の場合の証人とともに、接続詞と数量詞の数に関する帰納法によって証明されます。
- 可算言語における一貫した理論には可算モデル (@cor:henk-countable-model) があります。ゾーンの補題により、定理はあらゆるサイズの言語に当てはまります (@prop:henk-any-language)。
- 合同閉包は、union-find (@alg:henk-congruence-closure、@prop:henk-closure-correct) を使用して、閉じた方程式の有限セットがどの閉じた方程式を導出するかを計算します。
- プログラムは有効な文を列挙することはできますが (@prop:henk-listable)、妥当性を決定するプログラムはありません (@thm:henk-church)。完全性とはロジックに関するものです。第 11 章の不完全さは理論に関するものです。
