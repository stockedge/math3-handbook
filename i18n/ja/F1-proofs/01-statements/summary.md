---
title: 概要
---

- ステートメントとは、真または偽であるが、両方ではない文です (@def:statement)。その真理値は T または F です。質問、コマンド、および $x + 1 = 3$ などの自由文字を含む文はステートメントではありません。
- 接続語 $\neg$、$\wedge$、$\vee$ は新しいステートメントを構築し、結果の真理値は部分 (@def:connective) の真理値にのみ依存します。数学における「または」という単語は包括的です。
- $n$ 文字を含む式には、文字の真理値の選択ごとに 1 つずつ、$2^n$ 行を含む真理値表があります。
- 含意 $p \Rightarrow q$ は、$p$ が true で、$q$ が false (@def:implication) の場合にのみ false になります。誤った仮説の含意は真です。 「$q$の場合のみ$p$」および「$p$の場合は$q$が必要」は$p \Rightarrow q$を意味します。
- 二条件 $p \Leftrightarrow q$ は、$p$ と $q$ の真理値が同じ場合に true になります。 $(p \Rightarrow q) \wedge (q \Rightarrow p)$と同等です。
- 2 つの式は、真理値表 (@def:logical-equivalence) のすべての行で一致する場合、論理的に等価です ($A \equiv B$)。表または一連の法則によって同等性を証明します。
- ド・モルガンの法則: $\neg(p \wedge q) \equiv \neg p \vee \neg q$ および $\neg(p \vee q) \equiv \neg p \wedge \neg q$ (@prop:de-morgan-logic)。 $p \Rightarrow q \equiv \neg p \vee q$と$\neg(p \Rightarrow q) \equiv p \wedge \neg q$(@prop:implication-as-or)も。
- 含意は、その対偶の $\neg q \Rightarrow \neg p$ (@prop:contrapositive) と同等ですが、その逆の $q \Rightarrow p$ またはその逆の $\neg p \Rightarrow \neg q$ とは同等ではありません。
- トートロジーはすべての行で真であり、矛盾はすべての行で偽です (@def:tautology)。引数は、すべての前提が真であり、各行でその結論が真である場合に有効です。 Modus ponens、Modus tollens、および連鎖ルールが有効です。結論を肯定することと仮説を否定することは違います。
- Lean では、`theorem name : statement := proof` が結果を述べてそれを証明し、Lean は証明が正しい場合にのみその行を受け入れます。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $\neg p$ | $p$ ではなく、$p$ の否定 | |
| $p \wedge q$ | $p$ と $q$、$p$ と $q$ の結合 | @sec:not-and-or |
| $p \vee q$ | $p$ または $q$ (または両方)、$p$ と $q$ の論理和 | @sec:not-and-or |
| $p \Rightarrow q$ | $p$の場合は$q$。 $p$ から $q$ への影響 | @sec:if-then |
| $p \Leftrightarrow q$ | $q$ の場合に限り、$p$。二条件 | |
| $A \equiv B$ |式 $A$ と $B$ は論理的に同等です。 |
| `¬ ∧ ∨ → ↔` | Leanの接続詞 | @sec:lean |
