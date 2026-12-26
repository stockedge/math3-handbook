---
title: 論理的等価性
---

1 日についての 2 つの文を比較します。「寒くないし、雨も降っていない」と「寒くないし、雨も降っていない」です。 「寒い」は $p$、「雨が降っている」は $q$ で、$\neg(p \wedge q)$ と $\neg p \vee \neg q$ になります。以下にそれらの真理値表を並べて示します。

| $p$ | $q$ | | | | $\neg q$ | $\neg p \vee \neg q$ |
| --- | --- | --- | --- | --- | --- | --- |
| T | T | T | F | F | F | F |
| T | F | F | T | F | T | T |
| F | T | F | T | T | F | T |
| F | F | F | T | T | T | T |

4 番目と最後の列はどの行でも一致します。したがって、$p$ と $q$ が何を言おうと、その真理値が何であれ、2 つの式は同じ真理値を与えます。 1 つのステートメントを記述するには 2 つの方法があります。

::: definition def:logical-equivalence (論理的等価性)
2 つの式 $A$ と $B$ は、その中に出現するすべての文字の真理値表の各行に同じ真理値がある場合、**論理的に同等**です。次に、$A \equiv B$ と書きます。
:::

記号 $\equiv$ は接続詞ではありません。 $A \Leftrightarrow B$ は式であり、一部の行では true ですが、他の行では false になる可能性があります。 $A \equiv B$ は 2 つの式に関する主張で、$A \Leftrightarrow B$ がすべての行で true であることを示します。論理的等価性は、$(a + b)^2 = a^2 + 2ab + b^2$ などの代数における恒等式の論理バージョンであり、すべての数値 $a$ および $b$ に当てはまります。

::: proposition prop:de-morgan-logic (ド・モルガンの法則)
$p$ と $q$ をステートメントとします。それから
$$ \neg(p \wedge q) \equiv \neg p \vee \neg q \qquad\text{and}\qquad \neg(p \vee q) \equiv \neg p \wedge \neg q . $$
:::

::: proof
このセクションの冒頭にある表は、第一法則を証明しています。第 2 法則の場合:

| $p$ | $q$ | | | | $\neg q$ | $\neg p \wedge \neg q$ |
| --- | --- | --- | --- | --- | --- | --- |
| T | T | T | F | F | F | F |
| T | F | T | F | F | T | F |
| F | T | T | F | T | F | F |
| F | F | F | T | T | T | T |

4 番目と最後の列はどの行でも一致します。
:::

::: lean prop:de-morgan-logic
:::

言葉で言うと、「and」を否定するには、両方の部分を否定し、「and」を「or」に変更します。 「または」を否定するには、両方の部分を否定し、「または」を「および」に変更します。 「$x \ge 1$ および $x \le 2$」の否定は「$x < 1$ または $x > 2$」です。 「その数は偶数または素数である」の否定は「その数は奇数であり、素数ではない」です。

## 論理の法則

ド モルガンの法則は、私たちが常に使用する等価性の短いリストのうちの 2 つです。それぞれも同様に表で確認できます。

::: proposition prop:stmt-laws (論理の法則)
$p$、$q$、および $r$ をステートメントとします。

1. 二重否定: $\neg\neg p \equiv p$。
2. 交換法則: $p \wedge q \equiv q \wedge p$ および $p \vee q \equiv q \vee p$。
3. 結合法則: $(p \wedge q) \wedge r \equiv p \wedge (q \wedge r)$ および $(p \vee q) \vee r \equiv p \vee (q \vee r)$。
4. 分配法則: $p \wedge (q \vee r) \equiv (p \wedge q) \vee (p \wedge r)$ および $p \vee (q \wedge r) \equiv (p \vee q) \wedge (p \vee r)$。
5. べき等の法則: $p \wedge p \equiv p$ および $p \vee p \equiv p$。
:::

::: proof
1. $p$ が T、$\neg p$ が F、$\neg\neg p$ が T の場合。$p$ が F、$\neg p$ が T、$\neg\neg p$ が F の場合、両方の行で、$\neg\neg p$ の値は $p$ になります。
2. $\wedge$ と $\vee$ の定義は、その 2 つの部分を同じように扱います。「両方が true」と「少なくとも 1 つが true」は順序に依存しません。
3. 第一法則の各辺は、$p$、$q$、$r$ の 3 つすべてが真である場合に正確に真となります。 3 つすべてが偽である場合、第 2 法則の各側面はまさに偽となります。
5. $p \wedge p$ は、両方の部分が true の場合、つまり $p$ が true の場合に true になります。少なくとも 1 つの部分が true の場合、つまり $p$ が true の場合、$p \vee p$ は true になります。

分配法則 (パート 4) の場合、最初の法則には次の表があり、3 つの文字が 8 行あります。

| $p$ | $q$ | | | | $p \wedge q$ | $p \wedge r$ | $(p \wedge q) \vee (p \wedge r)$ |
| --- | --- | --- | --- | --- | --- | --- | --- |
| T | T | T | T | T | T | T | T |
| T | T | F | T | T | T | F | T |
| T | F | T | T | T | F | T | T |
| T | F | F | F | F | F | F | F |
| F | T | T | T | F | F | F | F |
| F | T | F | T | F | F | F | F |
| F | F | T | T | F | F | F | F |
| F | F | F | F | F | F | F | F |

5 番目と最後の列は一致しています。 2 番目の法則には同じサイズのテーブルがあり、@exr:stmt-second-distributive はこれを書くように求めます。
:::

分配法則は数の法則 $a(b + c) = ab + ac$ に似ており、積が $\wedge$、和が $\vee$ となります。ただし、ロジックにはそれらが 2 つありますが、数値には 1 つだけあります。$a + bc = (a + b)(a + c)$ はほとんどの数値で false です。

2 つのルールにより、より大きな数式内で法則を使用できるようになります。文字の真理値が何であれ、法則はすべての行で真であるため、どちらも成り立ちます。

::: remark rem:stmt-substitution (数式内で法則を使用する)
1. 論理的等価性では、文字を任意の式、つまりその文字が出現する各場所で同じ式に置き換えることができます。たとえば、$q$ の代わりに $\neg r$ を使用したド モルガンの第一法則は、$\neg(p \wedge \neg r) \equiv \neg p \vee \neg\neg r$ になります。
2. $A \equiv B$ であり、$A$ がより大きな式の一部である場合、その部分を $B$ に置き換えることができ、新しい式は古い式と同等になります。たとえば、$\neg\neg r \equiv r$ なので、$\neg p \vee \neg\neg r \equiv \neg p \vee r$ となります。
3. $A \equiv B$ と $B \equiv C$ の場合は、$A \equiv C$。したがって、チェーン $A \equiv B \equiv C \equiv \dots$ を作成し、最初と最後の式を読み取ることができます。
:::

## 他の形での影響

暗示には矢印のない 2 つの形式があります。どちらも第 3 章の多くの証拠の出典です。

::: proposition prop:implication-as-or (or としての意味合い)
$p$ と $q$ をステートメントとします。次に$p \Rightarrow q \equiv \neg p \vee q$。
:::

::: proof
| $p$ | $q$ | | | |
| --- | --- | --- | --- | --- |
| T | T | T | F | T |
| T | F | F | F | F |
| F | T | T | T | T |
| F | F | T | T | T |

3 番目と最後の列はどの行でも一致します。
:::

この命題は、@sec:if-then の約束が主張していることを示しています。「雨が降らないと、傘を持って行きます」。それと法則から、私たちは暗示の否定を得る。ステップをチェーンとして記述し、各ステップの理由を右側に示します。最初のステップでは @prop:implication-as-or を使用します。

::: example ex:stmt-negate-implication (含意の否定)
$$ \begin{aligned} \neg(p \Rightarrow q) &\equiv \neg(\neg p \vee q) && \text{implication as an or} \\ &\equiv \neg\neg p \wedge \neg q && \text{De Morgan's law} \\ &\equiv p \wedge \neg q && \text{double negation.} \end{aligned} $$
したがって、「雨が降ったら、傘を持って行きます」の否定は、「雨が降っているのに傘を持って行きません」となり、約束を破る @fig:stmt-promise-cases の 1 つのケースです。含意の否定は含意ではありません。
:::

ここで、$p \Rightarrow q$ の 2 つの部分を交換し、両方を否定します。結果は、含意 $p \Rightarrow q$ の **対比** $\neg q \Rightarrow \neg p$ です。 「雨が降ったら、傘を持って行きます」の対偶は、「傘を持って行かなければ、雨は降らない」です。つまり、傘がないと雨が降ることはあり得ないので、家に傘があれば雨は降っていないということになります。

::: proposition prop:contrapositive (含意とその対偶)
$p$ と $q$ をステートメントとします。次に$p \Rightarrow q \equiv \neg q \Rightarrow \neg p$。
:::

::: proof
@fig:stmt-equivalence-chain が描く一連の法則によってそれを証明します。ここでは、「OR としての暗示」で @prop:implication-as-or という名前が付けられています。
$$ \begin{aligned} p \Rightarrow q &\equiv \neg p \vee q && \text{implication as an or} \\ &\equiv q \vee \neg p && \text{commutative law} \\ &\equiv \neg\neg q \vee \neg p && \text{double negation} \\ &\equiv \neg q \Rightarrow \neg p && \text{implication as an or.} \end{aligned} $$
最後のステップでは、右から左に @prop:implication-as-or を使用します。$p$ の代わりに $\neg q$、$q$ (@rem:stmt-substitution) の代わりに $\neg p$ を使用します。
:::

::: figure fig:stmt-equivalence-chain {fig=f1-equivalence-chain width=1}
チェーンとしては@prop:contrapositiveの証。各矢印は 1 つの法則であり、各式はその前の式と同等であるため、最初の式は最後の式と同等です。
:::

法則の連鎖による証明には表は必要なく、2 つの公式が一致する理由が示されます。テーブルはすべての行をチェックするため、何も考える必要はありません。どちらも完全な証拠です。多くの文字を含む数式の場合、チェーンは短くなります。5 つの文字を含む表には 32 行があります。

::: proposition prop:stmt-iff-two-implications (2 つの意味としての双条件)
$p$ と $q$ をステートメントとします。次に$p \Leftrightarrow q \equiv (p \Rightarrow q) \wedge (q \Rightarrow p)$。
:::

::: proof
| $p$ | $q$ | | | | $p \Leftrightarrow q$ |
| --- | --- | --- | --- | --- | --- |
| T | T | T | T | T | T |
| T | F | F | T | F | F |
| F | T | T | F | F | F |
| F | F | T | T | T | T |

最後の 2 列はどの行でも一致します。
:::

これは、第 3 章のステートメント「$q$ の場合に限り $p$」を証明する方法です。$p \Rightarrow q$ を証明し、次に $q \Rightarrow p$ を証明します。

::: pitfall pit:stmt-four-implications
含意 $p \Rightarrow q$ には、逆の $q \Rightarrow p$、対偶の $\neg q \Rightarrow \neg p$、および逆の $\neg p \Rightarrow \neg q$ という 3 つの関連があります。対偶のみが含意と同等です。逆は逆の対偶なので、逆と同等です。整数の場合: 「$n$ が 4 で割り切れる場合、$n$ は偶数である」は真であり、その対偶の「$n$ が奇数である場合、$n$ は 4 で割り切れない」も同様です。その逆「$n$ が偶数の場合、$n$ は 4 で割り切れる」とその逆「$n$ が 4 で割り切れない場合、$n$ は奇数」は両方とも $n = 6$ では失敗します。
:::

::: pitfall pit:stmt-negate-and-carelessly
「$p$ および $q$」の否定は、「$p$ および $q$ ではない」ではありません。 「その数は偶数であり、10 より大きい」の否定は、「その数は奇数であるか、最大でも 10」です。数字 4 は元のステートメントを偽としますが、奇数ではありません。
:::

::: check chk:stmt-equivalence
1. 実数 $x$ および $y$ の場合、「not」という単語を付けずに「$x > 0$ および $y > 0$」を否定します。
2. 「整数が 5 で終わる場合、それは 5 で割り切れます」の対数とその逆を書きます。どちらが本当ですか?
3. 一連の法則によって $\neg(p \vee \neg q) \equiv \neg p \wedge q$ を証明してください。
4. $p \Rightarrow q$ は $\neg p \Rightarrow \neg q$ と同等ですか?決定する真理値表の行を与えます。
:::
