---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:sets-elements
1. $\{-2, -1, 0, 1, 2\}$、および $\{0, 1, 4\}$: 5 つの数字の 2 乗は $4, 1, 0, 1, 4$ であり、セットにはそれぞれが 1 回ずつリストされます。
2. 2、1、2。セット $\{\{1, 2\}\}$ には、セット $\{1, 2\}$ という 1 つの要素があります。セット $\{\varnothing, \{\varnothing\}\}$ には、2 つの異なる要素 $\varnothing$ と $\{\varnothing\}$ があります。
3. いいえ: 要素は $\{1\}$ と $2$ で、数字の 1 はそのどちらでもありません。はい: $\{1\}$ は要素です。
:::

::: answer chk:sets-subsets
1. 真、偽、偽、真、偽。 $2$ は要素ではないため、セット $\{2\}$ は $\{1, \{2\}\}$ のサブセットではありません。間隔 $[0, 1]$ には 0 と $0 \notin (0, 2)$ が含まれます。
2. $n = 4k$を$k \in \mathbb{Z}$にしましょう。次に、$n = 2(2k)$ と $2k \in \mathbb{Z}$ なので、$n$ は偶数になります。包含は適切です。$2$ は偶数ですが、$4k = 2$ には整数解 $k$ がありません。
3. $\varnothing$、$\{a\}$、$\{b\}$、$\{a, b\}$。
:::

::: answer chk:sets-operations
1. $A \cup B = \{1, 2, 3, 4, 5, 6, 8, 10\}$、$A \cap B = \{2, 4\}$、$A \setminus B = \{1, 3, 5\}$、$B \setminus A = \{6, 8, 10\}$、$A^{c} = \{6, 7, 8, 9, 10\}$。
2. $(0, 5) \cap [3, 8) = [3, 5)$と$(0, 5) \setminus [3, 8) = (0, 3)$。
3. $A \setminus (B \cup C)$ は領域 1 です。$(A \cup B) \cap C$ は領域 5、6、および 7 で構成されます。
:::

::: answer chk:sets-laws
1. $B \cap C$ は領域 6 と 7 で構成されているため、左側は領域 1、4、5、6、7 で構成されます。$A \cup B$ は 1、2、4、5、6、7 で構成され、$A \cup C$ は 1、3、4、5、6、7 で構成されます。共通の領域は 1、4、5、6、7 です。両者は一致します。
2. $x \in U$の場合: $x \in A \setminus B \iff (x \in A \text{ and } x \notin B) \iff (x \in A \text{ and } x \in B^{c}) \iff x \in A \cap B^{c}$。
3. いいえ、$A = B = C = \{1\}$ の場合、左側は $\{1\} \setminus \varnothing = \{1\}$、右側は $\varnothing \setminus \{1\} = \varnothing$ です。
:::

::: answer chk:sets-families
1. 各 $n$ は $A_n$ 内にあるため、結合は $\mathbb{N}$ です。 $A_3 \cap A_4 = \{3, 4\} \cap \{4, 5\} = \{4\}$。
2. $\bigcup_{n=1}^{\infty} [0, n] = [0, \infty)$。各 $x \geq 0$ は最大でも何らかの整数 $n$ であるためです。 $\bigcap_{n=1}^{\infty} [0, \tfrac1n] = \{0\}$: 数値 0 はすべての間隔にあり、各 $x > 0$ は $\tfrac1n < x$ ごとに間隔を離れます。
3. 間隔 $[0, \tfrac1n]$ は閉じているため、すべて 0 が含まれます。間隔 $(0, \tfrac1n)$ では 0 が省略され、正の数値はそれぞれ $n$ のままになります。
:::

::: answer chk:sets-power-products
1. $\{a, b\}$、$\{a, c\}$、$\{b, c\}$。 $\mathcal{P}(\{1\})$ には 2 つの要素があるため、$\mathcal{P}(\mathcal{P}(\{1\}))$ には $2^2 = 4$ があります。
2. $\{(0, 0), (0, 1), (1, 0), (1, 1)\}$。 $\{0, 1\}^3$ には $2^3 = 8$ 要素があります。
3. はい: $1 \in \{1, 2\}$ および $\{2\} \in \mathcal{P}(\{2\})$。
:::

::: answer chk:sets-russell
1. はい、行 $s_2$ および列 $s_2$ のエントリは 1 です。したがって、$s_2$ にはプロパティ $x \notin x$ がなく、$s_2$ は $R$ にありません。行 $s_2$ の $R$ のエントリは 0 です。
2. $\varnothing \notin \varnothing$ と $\{\varnothing\} \notin \{\varnothing\}$ なので、セットは $\{\varnothing, \{\varnothing\}\} = A$ になります。これは $A$ の要素ではありません。これには 2 つの要素がありますが、$\varnothing$ には要素がなく、$\{\varnothing\}$ には 1 つの要素があります。
3. この規則は男性についてのみ述べているため、理容師自身については何も述べられていません。彼女は剃っても剃らなくてもよく、どんな発言もそれ自体の否定にはつながりません。
:::

## 演習

::: solution exr:sets-list-elements
1. $\{-2, -1, 0, 1, 2\}$。
2. $x^2 = 2x$ は $x(x - 2) = 0$ を意味するため、セットは $\{0, 2\}$ になります。
3. $\{1, 4, 7, 10\}$。
4. 30 の約数は 1、2、3、5、6、10、15、30 で、奇数の場合は $\{1, 3, 5, 15\}$ になります。
5. $x + 5 = 2$ は $x = -3$ を与えますが、これは $\mathbb{N}$ にはありません。セットは$\varnothing$です。
:::

::: solution exr:sets-member-or-subset
1. そうです。
2. 両方とも真: $\{1\}$ は $A$ の要素であり、その唯一の要素 1 は $A$ にあります。
3. False: 2 は、$A$ の要素ではなく、要素 $\{2, 3\}$ の要素です。
4. 間違いです。$2 \notin A$ 以降です。 (ただし、$\{2, 3\} \in A$ は true です。)
5. $\varnothing \in A$ は false です。すべてのセットについて、$\varnothing \subseteq A$ は true です。
6. True: 要素は $1$、$\{1\}$、および $\{2, 3\}$ です。
:::

::: solution exr:sets-operations-compute
ここでは、$A = \{2, 4, 6, 8, 10, 12\}$、$B = \{1, 2, 3, 4, 6, 12\}$、および $C = \{8, 9, 10, 11, 12\}$ です。次に、$A \cap B = \{2, 4, 6, 12\}$、$A \cup C = \{2, 4, 6, 8, 9, 10, 11, 12\}$、$B \setminus A = \{1, 3\}$、$C^{c} = \{1, 2, \dots, 7\}$、$(A \cup B)^{c} = \{5, 7, 9, 11\}$、$A \cap B \cap C = \{12\}$。
:::

::: solution exr:sets-intervals
1. $(2, 4)$。
2. $[-1, 6]$。
3. $[-1, 2]$: $-1$ から 2 までの数値は残りますが、間隔 $(2, 6]$ によって省略されるため、2 は残ります。
4. $\{x \in \mathbb{R} \mid x \leq 0\} \cup (1, \infty)$、$(-\infty, 0] \cup (1, \infty)$ とも書きます。
5. $x^2 > 4$ は、$x > 2$ または $x < -2$ のときに成立するため、集合は $(-\infty, -2) \cup (2, \infty)$ になります。
:::

::: solution exr:sets-power-set-compute
1. $\varnothing$、$\{a\}$、$\{b\}$、$\{c\}$、$\{a, b\}$、$\{a, c\}$、$\{b, c\}$、$\{a, b, c\}$。
2. $\mathcal{P}(\varnothing) = \{\varnothing\}$と$\mathcal{P}(\mathcal{P}(\varnothing)) = \mathcal{P}(\{\varnothing\}) = \{\varnothing, \{\varnothing\}\}$。
3. $2^5 = 32$。セット $\mathcal{P}(\{1, 2\})$ には 4 つの要素があるため、そのパワー セットには $2^4 = 16$ 要素があります。
:::

::: solution exr:sets-product-compute
1. $A \times B = \{(1, x), (1, y), (1, z), (2, x), (2, y), (2, z)\}$と
$$ B \times A = \{(x, 1), (y, 1), (z, 1), (x, 2), (y, 2), (z, 2)\} . $$
2. $A \times A = \{(1, 1), (1, 2), (2, 1), (2, 2)\}$、および$\lvert A \times B \times A \rvert = 2 \cdot 3 \cdot 2 = 12$。
3. 両方のセットのペアの最初のエントリは $A$ と $B$ にあります。 $A \cap B = \varnothing$ なので、そのようなペアは存在せず、交差点は $\varnothing$ になります。
:::

::: solution exr:sets-union-subset
$A \subseteq B$ と仮定します。 @prop:sets-basic-laws、$B \subseteq A \cup B$のパート5による。他の包含については、$x \in A \cup B$ とします。次に$x \in A$または$x \in B$。最初のケースでは $A \subseteq B$ から $x \in B$、2 番目のケースでは一度に $x \in B$ になります。つまり、$A \cup B \subseteq B$、および$A \cup B = B$です。

逆に、$A \cup B = B$ と仮定し、$x \in A$ とします。次に、$x \in A \cup B$、$A \cup B = B$、つまり $x \in B$ です。したがって、$A \subseteq B$。
:::

::: solution exr:sets-difference-laws
1. 各 $x$: $x \in A \setminus (B \cup C)$ は、($x \in B$ または $x \in C$) ではなく、$x \in A$ を意味します。ド・モルガンの法則によれば、これは $x \in A$、$x \notin B$、$x \notin C$ となります。これは、($x \in A$ および $x \notin B$) および ($x \in A$ および $x \notin C$) と同じ、つまり $x \in (A \setminus B) \cap (A \setminus C)$ です。
2. 同様に、$x \in A$ ではなく ($x \in B$ および $x \in C$) は、$x \in A$ および ($x \notin B$ または $x \notin C$) を意味します。分配法則によれば、これは ($x \in A$ および $x \notin B$) または ($x \in A$ および $x \notin C$)、つまり $x \in (A \setminus B) \cup (A \setminus C)$ となります。
3. $x \in A \setminus (A \setminus B)$ は、($x \in A$ および $x \notin B$) ではなく、$x \in A$、つまり、$x \in A$ および ($x \notin A$ または $x \in B$) を意味します。 $x \in A$の場合、$x \notin A$の場合は不可能なので、これは$x \in A$と$x \in B$、つまり$x \in A \cap B$となります。
:::

::: solution exr:sets-false-laws
1. $A = \varnothing$ および $B = \{1\}$: 左側は $\{1\}$、右側は $\varnothing$ です。一般的には$(A \setminus B) \cup B = A \cup B$です。
2. $A = \{1\}$ および $B = C = \varnothing$: 左側は $\{1\}$、右側は $\varnothing$ です。左側には $A$ のすべてが含まれます。右側は$C$内の$A$の部分のみ。
3. $A = B = C = \{1\}$: 左側は $\{1\}$、右側は $\varnothing$ です。左側は $A$ の部分を $B \cap C$ 内に保持しますが、右側は保持しません。
4. $A = \{1\}$、$B = \varnothing$、$C = \{1\}$: どちらのユニオンも $\{1\}$ ですが、$A \neq B$ です。ユニオンは、$C$ 内の $A$ の部分を見ることができません。
:::

::: solution exr:sets-power-set-laws
1. $A \subseteq B$ と仮定し、$S \in \mathcal{P}(A)$ とします。次に、$S \subseteq A$ と $A \subseteq B$、つまり $S \subseteq B$ by @prop:sets-subset-basics、そして $S \in \mathcal{P}(B)$。逆に、$\mathcal{P}(A) \subseteq \mathcal{P}(B)$ とします。 $A \in \mathcal{P}(A)$ なので、$A \in \mathcal{P}(B)$、つまり $A \subseteq B$ ともなります。
2. $S \in \mathcal{P}(A \cap B)$ にしましょう。 $A \cap B \subseteq A$ と $A \cap B \subseteq B$ なので、$S \subseteq A$ と $S \subseteq B$ となり、$S \in \mathcal{P}(A) \cap \mathcal{P}(B)$ になります。逆に、$S \subseteq A$ と $S \subseteq B$ とします。各 $x \in S$ は $A$ と $B$ にあるため、$S \subseteq A \cap B$ になります。
3. $S \subseteq A$の場合は$S \subseteq A \cup B$、$S \subseteq B$についても同様です。 $A = \{1\}$ および $B = \{2\}$ の場合、セット $\{1, 2\}$ は $\mathcal{P}(A \cup B)$ にはありますが、$\mathcal{P}(A) \cup \mathcal{P}(B)$ にはありません。
:::

::: solution exr:sets-product-laws
各辺の要素は順序付けされたペアです。 $(x, y)$ ペアの場合:
$$ (x, y) \in A \times (B \cup C) \iff x \in A \text{ and } (y \in B \text{ or } y \in C) \iff (x \in A \text{ and } y \in B) \text{ or } (x \in A \text{ and } y \in C), $$
最後のステートメントには $(x, y) \in (A \times B) \cup (A \times C)$ と書かれています。中間のステップは、「or」に対する「and」の分配法則です。第 2 法則では、「または」の代わりに「および」を使用することで同じ証明が行われます。グリッドでは、$A \times (B \cup C)$ は $B \cup C$ の要素の行のセットであり、$B$ の行と $C$ の行の結合です。
:::

::: solution exr:sets-lean-laws
1. `ext x` の次の目標は `x ∈ A ∩ (B ∪ C) ↔ x ∈ A ∩ B ∪ A ∩ C` です。戦術 `simp only [Set.mem_inter_iff, Set.mem_union]` は、各メンバーシップを `x ∈ A`、`x ∈ B`、`x ∈ C` に `∧` と `∨` を加えたステートメントに変換します。したがって、目標は論理の法則であり、戦術 `tauto` がそれを証明しています。 Mathlib には `Set.inter_union_distrib_left` という法則があります。
2. `ext x` の後、戦術 `simp only [Set.mem_compl_iff, Set.mem_union, Set.mem_inter_iff]` は目標 `¬(x ∈ A ∨ x ∈ B) ↔ x ∉ A ∧ x ∉ B` を与えます。これはステートメントに関するド モルガンの法則であり、`tauto` がそれを証明します。 Mathlib には `Set.compl_union` という法則があります。
:::

::: hint exr:sets-symmetric-difference
1. $\{1, 2, 5\}$。パート 2 では、要素が結合内にあるが交差内にない場合、要素は 2 つのセットのうちの 1 つに正確に含まれます。パート 3 では、両側が、奇数のセット $A$、$B$、$C$ に含まれる要素のセット、つまり、ちょうど 1 つまたは 3 つすべてに含まれる要素のセットであることを示します。 @fig:venn-three では、両側は領域 1、2、3、および 7 で構成されます。パート 4 では、$X = A \mathbin{\triangle} B$ を試し、パート 2 と 3 を使用して、各解がそれと等しいことを示します。
:::

::: hint exr:sets-interval-families
1. $(0, 2)$。アルキメデスの性質により、$0 < x < 2$ を含む各 $x$ は、大きな $n$ の $\tfrac1n \leq x \leq 2 - \tfrac1n$ を満たします。 0と2は間隔がありません。
2. $\{0\}$、@ex:sets-intersection-intervals と同様。
3. $\varnothing$: 各実数 $x$ は、整数 $n > x$ の $[n, \infty)$ 内にありません。
4. $\mathbb{R}$と$\{1\}$。
:::

::: hint exr:sets-kuratowski
$a = b$ の場合、セット $\{\{a\}, \{a, b\}\}$ は 1 つの要素を持つ $\{\{a\}\}$ になります。したがって、2 つのセットには同じ数の要素があり、$c = d$ の場合は正確に $a = b$ になります。 $a \neq b$ の場合、1 要素セット $\{a\}$ は 1 要素セット $\{c\}$ と等しくなければならず、その後、$\{a, b\} = \{c, d\}$ は $b = d$ になります。より簡単な選択の場合は、$a = \{1\}$、$b = 2$、$c = \{2\}$、$d = 1$ を試してください。
:::

::: hint exr:sets-count-union
1. 3 つのセットは $\lvert A \rvert = \lvert A \setminus B \rvert + \lvert A \cap B \rvert$ とばらばらであり、$B$ も同じです。
2. $\lvert A \cup B \cup C \rvert = \lvert A \rvert + \lvert B \rvert + \lvert C \rvert - \lvert A \cap B \rvert - \lvert A \cap C \rvert - \lvert B \cap C \rvert + \lvert A \cap B \cap C \rvert$。右側の領域 1 ～ 7 がそれぞれどのくらいの頻度でカウントされるかを確認します。
3. $500 + 333 + 200 - 166 - 100 - 66 + 33 = 734$。
:::

::: hint exr:sets-power-set-induction
$a$ を含まないサブセットは、$A \setminus \{a\}$ のサブセットです。 $a$ を含むサブセット $S$ は、$A \setminus \{a\}$ のサブセット $S \setminus \{a\}$ と一致し、$a$ を追加し直すとこれが元に戻ります。したがって、$\mathcal{P}(A)$ は、それぞれ $\lvert \mathcal{P}(A \setminus \{a\}) \rvert$ サブセットの 2 つの素グループの結合です。 Mathlib の補題は、`s.powerset` の要素の数は `2 ^ s.card` であることを示しています。
:::

::: hint exr:sets-no-universal-set
1. $R_A \in A$ の場合、$x = R_A$ の定義では、@thm:russell のように、$R_A \notin R_A$ の場合に限り、$R_A \in R_A$ が与えられます。
2. セット $V$ にすべてのセットが含まれている場合、$R_V$ はセットとなり、パート 1 は $R_V \notin V$ を示します。
3. パート 1 では、セット $R_A$ が提供されます。 $A = \{\varnothing\}$、$R_A = \{\varnothing\}$、$\{\varnothing\} \notin \{\varnothing\}$用。
4. $W$ がすべてのセット $\{x\}$ のセットである場合、パート 2 に対して、$W$ の要素の結合にはすべてのセット $x$ が含まれます。
:::
