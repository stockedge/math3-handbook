---
title: 集合代数の法則
---

数値は、$a + b = b + a$ や $a(b + c) = ab + ac$ などの法則に従います。セットは、$\cup$、$\cap$、および補数について同じ種類の法則に従います。 $\cup$ は「or」に基づいて構築され、$\cap$ は「and」に基づいて構築され、補数は「not」に基づいて構築されるため、各集合の法則は論理の法則に由来します。証明方法は要素追跡で、@prop:extensionality を使用します。

::: proposition prop:sets-basic-laws (最初の和合法および交差法)
$A$、$B$、$C$をセットとします。次に:

1. $A \cup B = B \cup A$ および $A \cap B = B \cap A$;
2. $(A \cup B) \cup C = A \cup (B \cup C)$ および $(A \cap B) \cap C = A \cap (B \cap C)$;
3. $A \cup A = A$ および $A \cap A = A$;
4. $A \cup \varnothing = A$ および $A \cap \varnothing = \varnothing$;
5. $A \cap B \subseteq A \subseteq A \cup B$。
:::

::: proof
パート 2 の最初の法則を証明します。他の法則も同様に、一致する論理法則に従います。各 $x$ について、
$$ \begin{aligned} x \in (A \cup B) \cup C &\iff (x \in A \text{ or } x \in B) \text{ or } x \in C \\ &\iff x \in A \text{ or } (x \in B \text{ or } x \in C) \\ &\iff x \in A \cup (B \cup C) . \end{aligned} $$
最初と最後のステップは共用体の定義で、2 回使用されます。中間のステップは、第 1 章の法則 $(P \lor Q) \lor R \iff P \lor (Q \lor R)$ です。したがって、2 つのセットは同じ要素を持ち、等しいです。
:::

この証明は双条件の連鎖であり、両方の包含を一度に証明します。この種の連鎖は、各ステップが論理の法則である場合、最短の証明となります。ステップについてさらに検討が必要な場合は、2 つの個別の内容がより明確になります。次の証明は両方のスタイルを示しています。

::: proposition prop:distributive-sets (分配法則)
$A$、$B$、$C$をセットとします。それから
$$ A \cap (B \cup C) = (A \cap B) \cup (A \cap C) \quad\text{and}\quad A \cup (B \cap C) = (A \cup B) \cap (A \cup C) . $$
:::

::: proof
第一法則を 2 つの包含によって証明します。

$x \in A \cap (B \cup C)$ にしましょう。次に、$x \in A$、そして $x \in B$ または $x \in C$。 2 つのケースを見てみましょう。 $x \in B$ の場合は、$x \in A$ と $x \in B$、つまり $x \in A \cap B$ になります。 $x \in C$の場合は同様に$x \in A \cap C$となります。どちらの場合も $x \in (A \cap B) \cup (A \cap C)$ です。

では、$x \in (A \cap B) \cup (A \cap C)$ にしてみましょう。次に、$x \in A \cap B$ または $x \in A \cap C$。最初のケースでは、$x \in A$ と $x \in B$。次に、$x \in B \cup C$、つまり $x \in A \cap (B \cup C)$ です。 2 番目のケースは、$B$ の代わりに $C$ を使用しても同様です。したがって、2 つのセットは等しいです。

第 2 法則では、チェーンを使用します。各 $x$ について、
$$ x \in A \cup (B \cap C) \iff P \lor (Q \land R) \iff (P \lor Q) \land (P \lor R) \iff x \in (A \cup B) \cap (A \cup C), $$
ここで、$P$、$Q$、および $R$ は、ステートメント $x \in A$、$x \in B$、および $x \in C$ です。中間ステップは、第 1 章の「and」に対する「or」の分配法則です。
:::

ベン図は法則を推測し、それを確認するのに役立ちます。 @fig:venn-three では、$B \cup C$ は領域 2 ～ 7 の集合であるため、$A \cap (B \cup C)$ は領域 4、5、7 で構成されます。右側では、$A \cap B$ は領域 4 と 7 で構成され、$A \cap C$ は領域 5 と 7 で構成され、これらの和集合は領域 4、5、7 で構成されます。両者は一致します。 8 つの地域がメンバーシップの 8 つのパターンすべてをカバーしているため、このチェックは実際には証明となります。 4 セット以上の場合、ディスクではすべてのパターンを表示できないため、写真よりも上記の証明の論理の方が安全です。

## ド・モルガンの法則

第 1 章では、「($P$ または $Q$) ではない」は「($P$ ではない) および ($Q$ ではない)」を意味し、「($P$ および $Q$) ではない」は「($P$ ではない) または ($Q$ ではない)」を意味することを示しました。これらはステートメントに関するド・モルガンの法則です。セットの場合、補集合が結合と交差にどのように作用するかを示します。

::: theorem thm:de-morgan-sets (集合に関するド・モルガンの法則)
$A$ と $B$ をユニバーサル セット $U$ のサブセットとする。それから
$$ (A \cup B)^{c} = A^{c} \cap B^{c} \quad\text{and}\quad (A \cap B)^{c} = A^{c} \cup B^{c} . $$
:::

::: proof
各 $x \in U$ について、
$$ x \in (A \cup B)^{c} \iff \text{not } (x \in A \text{ or } x \in B) \iff x \notin A \text{ and } x \notin B \iff x \in A^{c} \cap B^{c} . $$
中間のステップは、ステートメントに関するド・モルガンの法則です。第 2 法則は、「and」と「or」を入れ替えた同じ証明です。
:::

::: lean thm:de-morgan-sets
:::

@fig:de-morgan-sets は第一法則を示します。同じ証明により、$U$ の代わりに $C$ を設定した法則が $C \setminus (A \cup B) = (C \setminus A) \cap (C \setminus B)$ として得られます。

::: figure fig:de-morgan-sets {fig=f1-de-morgan-sets width=1.0}
ド・モルガンの法則 $(A \cup B)^{c} = A^{c} \cap B^{c}$。 (a) $A$ と $B$ の結合。 (b) $U$ のその補数。 (c) $A$ と $B$ の補色。それぞれ明るい色合いです。 2 つの色合いは、(b) の領域である強い領域で重なっています。
:::

## 含まれる法律

::: proposition prop:sets-subset-intersection (包含と交差)
$A$ および $B$、$A \subseteq B$ のセットの場合は、$A \cap B = A$ の場合に限ります。
:::

::: proof
$A \subseteq B$ と仮定します。 @prop:sets-basic-laws、$A \cap B \subseteq A$のパート5による。他の包含については、$x \in A$ とします。次に、$x \in B$、$A \subseteq B$なので、$x \in A \cap B$。したがって、$A \cap B = A$。

逆に、$A \cap B = A$ と仮定し、$x \in A$ とします。次に、$x \in A \cap B$、つまり $x \in B$ です。したがって、$A \subseteq B$。
:::

同じ事実が共用体にも当てはまります: $A \cup B = B$ の場合に限り、$A \subseteq B$。 @exr:sets-union-subset でそれを証明します。

## 偽りの法律

正しく見えるすべての公式が法則であるわけではありません。 $(A \cup B) \setminus B = A$は全セットですか？ $A = B = \{1\}$ を試してください。左側が$\{1\} \setminus \{1\} = \varnothing$、右側が$\{1\}$です。したがって、この公式は誤りであり、1 つの反例がこれを証明しています。正しい法則は $(A \cup B) \setminus B = A \setminus B$ です。$B$ を削除すると、$B$ 内の $A$ の部分も削除されます。

::: check chk:sets-laws
1. @fig:venn-three の領域を使用して、$A \cup (B \cap C) = (A \cup B) \cap (A \cup C)$ を確認します。
2. 一連の双条件式を使用して、$U$ のサブセット $A$ および $B$ について $A \setminus B = A \cap B^{c}$ を証明します。
3. $A \setminus (B \setminus C) = (A \setminus B) \setminus C$は全セットですか？ $A = B = C = \{1\}$をテストします。
:::
