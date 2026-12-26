---
title: 演習
---

::: exercise exr:sets-list-elements {level=1}
各セットの要素をリストします。

1. $\{x \in \mathbb{Z} \mid \lvert x \rvert \leq 2\}$。
2. $\{x \in \mathbb{R} \mid x^2 = 2x\}$。
3. $\{3k + 1 \mid k \in \{0, 1, 2, 3\}\}$。
4. $\{n \in \mathbb{N} \mid n \text{ divides } 30 \text{ and } n \text{ is odd}\}$。
5. $\{x \in \mathbb{N} \mid x + 5 = 2\}$。
:::

::: exercise exr:sets-member-or-subset {level=1}
$A = \{1, \{1\}, \{2, 3\}\}$ にしましょう。本当か嘘か?

1. $1 \in A$。
2. $\{1\} \in A$と$\{1\} \subseteq A$。
3. $2 \in A$。
4. $\{2, 3\} \subseteq A$。
5. $\varnothing \in A$と$\varnothing \subseteq A$。
6. $\lvert A \rvert = 3$。
:::

::: exercise exr:sets-operations-compute {level=1}
$U = \{1, 2, \dots, 12\}$、$A = \{n \in U \mid n \text{ is even}\}$、$B = \{n \in U \mid n \text{ divides } 12\}$、$C = \{n \in U \mid n \geq 8\}$とします。 $A \cap B$、$A \cup C$、$B \setminus A$、$C^{c}$、$(A \cup B)^{c}$、$A \cap B \cap C$ を見つけます。
:::

::: exercise exr:sets-intervals {level=1}
各セットを区間または区間の和集合として記述します。

1. $[-1, 4) \cap (2, 6]$。
2. $[-1, 4) \cup (2, 6]$。
3. $[-1, 4) \setminus (2, 6]$。
4. $\mathbb{R}$ の $(0, 1]$ の補数。
5. $\{x \in \mathbb{R} \mid x^2 > 4\}$。
:::

::: exercise exr:sets-power-set-compute {level=1}
1. $\mathcal{P}(\{a, b, c\})$ の要素をリストします。
2. $\mathcal{P}(\varnothing)$ と $\mathcal{P}(\mathcal{P}(\varnothing))$ の要素をリストします。
3. $\mathcal{P}(\{1, 2, 3, 4, 5\})$ と $\mathcal{P}(\mathcal{P}(\{1, 2\}))$ には要素がいくつありますか?
:::

::: exercise exr:sets-product-compute {level=1}
$A = \{1, 2\}$ と $B = \{x, y, z\}$ とします。

1. $A \times B$ と $B \times A$ の要素をリストします。
2. $A \times A$の要素を列挙し、$\lvert A \times B \times A \rvert$を与えます。
3. $(A \times B) \cap (B \times A)$ を見つけます。
:::

::: exercise exr:sets-union-subset {level=2}
$A$と$B$をセットとします。 $A \cup B = B$ の場合に限り、$A \subseteq B$ であることを証明します。
:::

::: exercise exr:sets-difference-laws {level=2}
$A$、$B$、$C$をセットとします。要素追跡によって証明します。

1. $A \setminus (B \cup C) = (A \setminus B) \cap (A \setminus C)$;
2. $A \setminus (B \cap C) = (A \setminus B) \cup (A \setminus C)$;
3. $A \setminus (A \setminus B) = A \cap B$。
:::

::: exercise exr:sets-false-laws {level=2}
各式は一部のセットでは false になります。これを示すセットを見つけて、エラーを説明するベン図を描きます。

1. $(A \setminus B) \cup B = A$。
2. $A \cup (B \cap C) = (A \cup B) \cap C$。
3. $A \setminus (B \setminus C) = (A \setminus B) \setminus C$。
4. $A \cup C = B \cup C$の場合は$A = B$。
:::

::: exercise exr:sets-power-set-laws {level=2}
$A$と$B$をセットとします。

1. $\mathcal{P}(A) \subseteq \mathcal{P}(B)$ の場合に限り、$A \subseteq B$ であることを証明します。
2. $\mathcal{P}(A \cap B) = \mathcal{P}(A) \cap \mathcal{P}(B)$ を証明してください。
3. $\mathcal{P}(A) \cup \mathcal{P}(B) \subseteq \mathcal{P}(A \cup B)$ であることを証明し、2 つのセットが異なる可能性があることを例で示します。
:::

::: exercise exr:sets-product-laws {level=2}
$A$、$B$、$C$をセットとします。 $A \times (B \cup C) = (A \times B) \cup (A \times C)$ と $A \times (B \cap C) = (A \times B) \cap (A \times C)$ を証明してください。 @fig:product-grid のように、最初の法則をグリッドで描画します。
:::

::: exercise exr:sets-lean-laws {level=2 lean=true}
Lean with Mathlib では、セット `A : Set α` は `α` 型のオブジェクトのプロパティであり、`x ∈ A` は `x` のそのプロパティです。 2 つのセットは、同じ要素を持つ場合に等しいです。これが補題 `Set.ext`、つまり @prop:extensionality の規則です。

1. 集合 `A B C : Set α` に対する @prop:distributive-sets の第一分配法則を証明します。 `ext x` から開始して、1 つの要素 `x` の等価性を `↔` に減らします。
2. ド・モルガンの法則の最初の @thm:de-morgan-sets を証明します。Leanは `A` の補数を `Aᶜ` と書きます。
:::

::: exercise exr:sets-symmetric-difference {level=3}
2 つのセットの対称的な差分は $A \mathbin{\triangle} B = (A \setminus B) \cup (B \setminus A)$ で、これは $A$ と $B$ のいずれかに正確に含まれる要素のセットです。

1. $\{1, 2, 3, 4\} \mathbin{\triangle} \{3, 4, 5\}$ を計算し、ベン図で $A \mathbin{\triangle} B$ をシェーディングします。
2. $A \mathbin{\triangle} B = (A \cup B) \setminus (A \cap B)$、$A \mathbin{\triangle} \varnothing = A$、$A \mathbin{\triangle} A = \varnothing$ であることを証明してください。
3. $(A \mathbin{\triangle} B) \mathbin{\triangle} C = A \mathbin{\triangle} (B \mathbin{\triangle} C)$ を証明してください。
4. $A \mathbin{\triangle} X = B$ には、指定されたセット $A$ および $B$ に対して、解 $X$ が 1 つだけあることを示します。
:::

::: exercise exr:sets-interval-families {level=3}
各結合または交差を見つけて、2 つの包含によって答えを証明します。

1. $\bigcup_{n=1}^{\infty} [\tfrac1n, 2 - \tfrac1n]$。
2. $\bigcap_{n=1}^{\infty} (-\tfrac1n, \tfrac1n)$。
3. $\bigcap_{n=1}^{\infty} [n, \infty)$。
4. $\bigcup_{n=1}^{\infty} [-n, n]$と$\bigcap_{n=1}^{\infty} (1 - \tfrac1n, 1 + \tfrac1n)$。
:::

::: exercise exr:sets-kuratowski {level=3}
$(a, b) = \{\{a\}, \{a, b\}\}$ を @rem:sets-kuratowski のように定義します。 $a = c$ および $b = d$ のときに $\{\{a\}, \{a, b\}\} = \{\{c\}, \{c, d\}\}$ が正確に成り立つことを証明します。 $a = b$ と $a \neq b$ のケースは分けて扱います。次に、より単純な選択 $\{a, \{b\}\}$ が失敗することを示します。つまり、$\{a, \{b\}\} = \{c, \{d\}\}$ ではなく $(a, b) \neq (c, d)$ を使用して、$a$、$b$、$c$、$d$ を見つけます。
:::

::: exercise exr:sets-count-union {level=3}
有限セットの場合は、$\lvert A \cup B \rvert = \lvert A \rvert + \lvert B \rvert - \lvert A \cap B \rvert$。

1. この法則を証明してください。 $A \cup B$ は、素セット $A \setminus B$、$A \cap B$、および $B \setminus A$ の和集合として記述します。
2. @fig:venn-three の領域を含む $\lvert A \cup B \cup C \rvert$ のルールを見つけます。
3. 1 から 1000 までの整数のうち、2、3、または 5 で割り切れる整数はいくつありますか?
:::

::: exercise exr:sets-power-set-induction {level=3 lean=true}
@prop:sets-power-set-size を 2 番目の方法で証明します。 $A$ に $n + 1$ 要素があり、1 つの要素 $a \in A$ を固定します。 $A$ のサブセットを、$a$ を含むサブセットと含まないサブセットに分割します。各グループに $\mathcal{P}(A \setminus \{a\})$ と同じ数のメンバーがいることを示します。 $\lvert \mathcal{P}(A) \rvert = 2 \lvert \mathcal{P}(A \setminus \{a\}) \rvert$ と結論付けます。第 7 章では、このステップを帰納法による証明に変えます。 Lean with Mathlib では、有限集合 `s : Finset α` の結果は補題 `Finset.card_powerset` になります。それを見つけて、その声明を読んでください。
:::

::: exercise exr:sets-no-universal-set {level=4 source=vanheijenoort1967}
1902 年にラッセルがフレーゲに宛てた手紙 [@vanheijenoort1967, pages 124 to 125] は、フレーゲの規則が矛盾につながることを示しています。 @sec:russell-paradox の分離公理を使用します。各セット $A$ と各プロパティ $P$、$\{x \in A \mid P(x)\}$ はセットです。

1. $A$をセットとし、$R_A = \{x \in A \mid x \notin x\}$とします。 $R_A \notin A$ を証明してください。
2. すべてのセットを要素として含むセットは存在しないと結論付けます。
3. 各集合 $A$ に対して、$A$ の要素ではない集合が存在することを証明し、$A = \{\varnothing\}$ のときに 1 つを見つけます。
4. 1 つの要素を含むすべてのセットの集合がセットではない理由を説明してください。 (そこから、集合の集合を結合して、すべての集合の集合を構築できることを示してください。)
:::

## それについて話してください

- なぜ $\{1, 2\} = \{2, 1\}$ ではなく $(1, 2) \neq (2, 1)$ なのかをパートナーと話し合ってください。日常生活の中で、順序が重要なものとそうでないものを 3 つ見つけてください。
- 友達に $\in$ と $\subseteq$ の違いを箱を使って説明します。次に、$\varnothing \in \varnothing$ か $\varnothing \subseteq \varnothing$ かを尋ねます。
- 3 つのディスクを使用したベン図が 3 セットの法則を証明する理由、および 4 つのセットには 4 つのディスクでは不十分な理由について話し合います。 16 個の領域すべてを含む 4 つのセットを描画してみてください。
- 2 つの包含による $A \cap (B \cup C) = (A \cap B) \cup (A \cap C)$ の証明を誰かに教えてください。各ステップで、どの論理法則またはどの定義が使用されているかを言わせます。
- 小規模なプロジェクト: 各棚の本や各リストのアイテムなど、図書館または店舗が使用するセットのファミリーを検索します。結合と交差をいくつか書き、素な 2 つを見つけます。
