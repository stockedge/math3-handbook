---
title: 概要
---

- Tait の $\forall X.A$ 句は、型自体 (@eq:girsn-tait-forall、@fig:girsn-circle) を含むインスタンスのセットから型のセットを定義します。純粋な用語をカリー (@lem:girsn-erasure) のスタイルで扱うだけで十分です。
- 簡約可能性の候補は、CR1、CR2、および CR3 を含む項のセット (@def:girsn-neutral、@def:girsn-candidate) です。 SN が最大の候補で、$\mathrm{N}_0$ が最小の候補であり、候補は矢印の下と空ではない交差点 (@prop:girsn-sn-candidate、@prop:girsn-arrow、@prop:girsn-forall、@fig:girsn-lattice) の下で閉じられます。 `Least` は、有限の項セット内で $\mathrm{N}_0$ を見つけます。
- タイプは、すべての候補 (@def:girsn-interpretation、@thm:girsn-candidates) の共通部分として $\forall X$ を使用して候補として読み取られ、タイプの置換は読み取りと一致します (@prop:girsn-substitution)。
- すべての型付き項はその型の解釈 (@thm:girsn-adequacy) に含まれるため、システム F のすべての項は強力に正規化されます (@thm:girsn-girard、@fig:girsn-opening)。 `Longest` は、最長の短縮の長さである $\nu$ を計算します。
- $\forall X.X$ 型を持つ閉じた項はないため、2 次命題論理は一貫しています (@thm:girsn-consistency)。証明は項のすべての集合にわたって定量化され、二次算術では定理 (@thm:girsn-unprovable、@fig:girsn-strength) を証明できません。
- システム F は、2 次算術で合計を証明する関数 (@thm:girsn-representable) を定義します。その中にはアッカーマン・ペーター関数があり、その正規化には原始的な再帰ステップ数 (@prop:girsn-ackermann) よりも多くのステップが必要です。
- Leanでは、候補は述語 `T → Prop` であり、`Prop` は述語的 (@sec:girsn-lean) であるため、それらすべての交差もまたそのような述語になります。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\Lambda(M)$ |用語内のシンボル $\Lambda$ の数 | |
| $\mathcal{C}$ |すべての可約性候補のセット | @sec:girsn-candidates |
| $R \to S$ | 2 つの項セットの矢印 | @sec:girsn-candidates |
| $\mathrm{N}_0$ |最も少ない候補 | @sec:girsn-candidates |
| $\rho[X \mapsto R]$ | $X$ で評価が変更されました | |
| $[\![A]\!]\rho$ |候補による型の解釈 | @sec:girsn-interpretation |
| $\mathsf{PA}_2$ | 2次算術 | @sec:girsn-consistency |
