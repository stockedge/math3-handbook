---
title: 概要
---

- BHK 解釈では、式の証明を構造として読み取り、含意の証明を方法として読み取ります (@def:cuho-bhk)。この読み方の論理は直観主義的論理です。
- 証明項は、第 2 章の $\bot$ および $\operatorname{abort}$ (@def:cuho-proof-term) で入力された項です。自然演繹の各導出には証明項があり、各証明項には導出 (@alg:cuho-extract、@prop:cuho-proof-to-term、@fig:cuho-opening) があるため、閉項 (@thm:cuho-curry-howard) がある場合、式は直観的に正確に導出可能です。
- 迂回は、前のステップで導入された接続詞、中止またはケースの削除であり、それを削除することは削減ステップ (@def:cuho-detour、@fig:cuho-detour、@alg:cuho-normalize) です。すべての証明項には正規形 (@thm:cuho-normalization、@lem:cuho-abort) があります。
- 通常の用語は、導入、スパイン、スパインの中止、およびスパインのケース (@lem:cuho-normal-shape) であるため、部分式プロパティ (@thm:cuho-subformula) を持ちます。これにより、ロジックに一貫性があり (@prop:cuho-consistency)、論理和プロパティ (@prop:cuho-disjunction) が与えられます。
- 通常の項による検索では、$\vee$ のない式 (@alg:cuho-inhabit、@thm:cuho-inhabitation-decidable、@fig:cuho-search) の存在が決定され、その失敗したツリーは、パースの法則に証明がない理由 (@prop:cuho-peirce) を示します。接続詞が $\to$ のみである数式の場合、問題は PSPACE 完全 (@thm:cuho-statman) です。
- クリプキ モデル (@def:cuho-kripke、@def:cuho-forcing、@lem:cuho-persistence、@fig:cuho-kripke) は健全 (@prop:cuho-kripke-sound) であり、素数理論の標準モデル (@thm:cuho-kripke-complete、@lem:cuho-prime、@lem:cuho-truth、@fig:cuho-canonical) によって有限モデルについては完全です。プログラムが対抗モデル (@alg:cuho-kripke) を見つけます。
- 否定的な変換では、古典的な論理が直観主義的な論理に埋め込まれます (@def:cuho-negative、@lem:cuho-stable、@prop:cuho-double-negation)。古典的な法則は制御演算子の一種であり、Leanは計算を行わない公理からそれらを取得します。
- F6 へのリンク セクションで述べられているように、$\to$、$\wedge$、および真の公式 $\top$ の証明項は、デカルト閉圏、つまり原子上の自由圏を形成します。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\Gamma \vdash_{\mathrm{i}} A$ | $A$ は、$\Gamma$ からの直感的な派生です。 |
| $\operatorname{abort}_A M$ | $\bot$ の証明 $M$ から作成された $A$ の証明 | |
| $\operatorname{inl}_B M$、$\operatorname{inr}_A M$ | $A$ と $B$ の証明から作成された $A \vee B$ の証明 | @sec:cuho-correspondence |
| $\operatorname{case} M \operatorname{of} \operatorname{inl} x \Rightarrow N_1 \mid \operatorname{inr} y \Rightarrow N_2$ |論理和の証明 $M$ に関する事例別の証明 | |
| $E[M]$ |主要部分 $M$ による消去 | |
| $\operatorname{Sub}(A)$ | $A$ | の部分式のセット|
| $w \Vdash A$、$w \nVdash A$ |世界 $w$ は $A$ を強制法しますが、$A$ は強制法しません | @sec:cuho-kripke |
| $A^{\mathrm{N}}$、$\Gamma^{\mathrm{N}}$ |数式、一連の数式の否定的な変換 | |
