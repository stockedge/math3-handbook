---
title: 後継者、限界、そしてブラリとフォルティのパラドックス
---

それぞれの自然数には次の自然数があります。各順序数にも 1 つあるため、順序数の列が止まることはありません。ただし、この線には、直前に順序数が来ない $\omega$ のような点もあります。このセクションでは、順順序数を 3 種類に分類し、順順序数が多すぎて集合を形成できないことを示します。

## 後継者

::: definition def:wo-successor (後続序数)
順序数 $\alpha$ の *後継* は $\alpha + 1 = \alpha \cup \{\alpha\}$ です。順序数 $\beta$ は、ある順序数 $\alpha$ の $\beta = \alpha + 1$ の場合、**後継順序数**です。
:::

::: lean def:wo-successor
:::

::: proposition prop:wo-successor-least (後継者は次の序数です)
各順序数 $\alpha$ について、セット $\alpha + 1$ は順序数 $\alpha < \alpha + 1$ であり、$\alpha < \beta < \alpha + 1$ を伴う順序数 $\beta$ はありません。
:::

::: proof
集合 $\alpha \cup \{\alpha\}$ は順序数の集合です。これは推移的です。$\alpha$ の要素は $\alpha$ にあり、$\alpha$ の要素は $\alpha \cup \{\alpha\}$ にあります。つまり、@prop:wo-sup による順序数です。 $\alpha$ が含まれているため、$\alpha < \alpha + 1$ になります。 $\beta \in \alpha + 1$ の場合は、$\beta \in \alpha$ または $\beta = \alpha$、つまり $\beta \le \alpha$ になります。したがって、これらの間に厳密に $\beta$ が存在することはありません。
:::

::: lean prop:wo-successor-least
:::

自然数 $n$ の場合、第 2 章と同様に、後続の $n \cup \{n\}$ は $n + 1$ です。 $\omega$ の後続は、@ex:wo-order-types の順序数である $\omega + 1$ です。マップ $\alpha \mapsto \alpha + 1$ は単射的です。$\alpha$ は $\alpha + 1$ の最大の要素であるため、$\alpha + 1$ から読み取ることができます。

## 限界

::: definition def:wo-limit (極限序数)
**限界順順序数**は、$0$ でも後続順順序数でもない順序です。
:::

::: lean def:wo-limit
:::

::: proposition prop:wo-three-kinds (ゼロ、後継者、または制限)
各順序数 $\alpha$ は、$0$、後続順序数、限界順序数のいずれかになります。さらに:

1. $\alpha$ は、$\alpha$ に最大の要素 $\beta$ があり、次に $\alpha = \beta + 1$ がある場合の後継順序数です。
2. $\alpha$ は、$\alpha \ne 0$ および $\alpha = \sup \alpha$ の場合、つまり、各 $\beta < \alpha$ および $\beta + 1 < \alpha$ の場合の極限順序です。
:::

::: proof
3 種類は重複しません。$\alpha + 1$ には $\alpha$ が含まれているため、$0$ は後継ではなく、制限は残りとして定義されます。

1. $\beta + 1$ の最大の要素は $\beta$ です。逆に、$\beta$を$\alpha$の最大の要素とする。すると、$\alpha$の各要素は$\le \beta$なので、$\alpha \subseteq \beta + 1$となります。 $\beta + 1 \subseteq \alpha$、$\beta \in \alpha$、$\beta \subseteq \alpha$とも。ということで$\alpha = \beta + 1$。
2. $\alpha \ne 0$ にしましょう。和集合 $\sup \alpha = \bigcup \alpha$ は、@prop:wo-sup による $\alpha$ の要素の最小上限です。 $\alpha$ に最大の要素 $\beta$ がある場合、$\sup \alpha = \beta \ne \alpha$ になります。そうでない場合、各 $\beta < \alpha$ には $\beta < \gamma < \alpha$ を含むいくつかの $\gamma$ があるため、$\beta + 1 \le \gamma < \alpha$ になります。 $\alpha$ の要素には、$\alpha$ および $\sup \alpha = \alpha$ を下回る上限はありません。
:::

::: lean prop:wo-three-kinds
:::

::: example ex:wo-limits (極限序数)
1. 最小制限の順序数は $\omega$ です。各自然数は $0$ またはその後継であり、$\omega$ には最大の要素はありません。これが、無限の公理が必要な理由です。無限の公理がなければ、限界順序の必要性は存在しません。
2. @ex:wo-order-types の順序数 $\omega \cdot 2$ は極限であり、$\omega$ の次の極限です。それらの間には後継者 $\omega + 1, \omega + 2, \dots$ が横たわっています
3. 順序数 $\omega^2$ は制限であり、その下の $m \ge 1$ の順序数 $\omega \cdot m$ も制限です。 @fig:wo-lex-planeの点$(m, 0)$です。
:::

@fig:wo-successor-limitは3種類を描きます。 3 つのケースについては第 4 章で説明します。順序数に対する帰納法または再帰では、$0$、後続および極限が別個のケースとして扱われます。制限値 $\lambda$ では、値は $\lambda$ より下のすべての値から (多くの場合、上限として) 構築されます。

::: figure fig:wo-successor-limit {fig=f3-wo-successor-limit width=0.95}
$\omega \cdot 2 + 3$ までの順序数。小さな点は、$0$ と後続の順序数です。リングは極限順序数 $\omega$ および $\omega \cdot 2$ です。$\omega$ の各コピーはリングに向かって群がり、リングの直前には点が来ません。
:::

## ブラリとフォルティのパラドックス

順序数の各セット $S$ には @prop:wo-sup による最高値 $\sup S$ があり、$\sup S + 1$ は $S$ の各要素の上の順序数になります。したがって、すべての順序数を要素として持つ順序数のセットはありません。

::: theorem thm:wo-burali-forti (ブラリ・フォルティ)
要素が順序数そのものである集合は存在しません。さらに厳密に言えば、すべての順序数を含むセットは存在しません。
:::

::: proof
$\Omega$ がすべての順序数を含むセットであるとします。分離により、集合 $\mathrm{On} = \{x \in \Omega : x \text{ is an ordinal}\}$ が存在し、それはすべての順序数の集合になります。順序数の各要素は順序数 (@prop:wo-ordinal-elements) であるため、これは推移的です。 @prop:wo-sup は順序数そのものです。つまり、$\mathrm{On} \in \mathrm{On}$ であり、順序数自体は要素ではありません。
:::

::: lean thm:wo-burali-forti
:::

この矛盾を引き起こす議論は **Burali-Forti のパラドックス**です。つまり、順序数は適切に順序付けされているため、順序数である順序タイプを持ちます。この順序数は最も偉大なものですが、後継者がいます。各プロパティが集合を定義する素朴な集合理論では、議論は矛盾します。 ZFC では、これは定理です。「$x$ は順順序数である」というプロパティは集合を定義しません。これは、すべての順序数のクラスであるクラス (@def:zfc-class) を定義します。私たちはそれを $\mathbf{Ord}$ と書き、@fig:wo-burali-forti がそれを描きます。

::: figure fig:wo-burali-forti {fig=f3-wo-burali-forti width=0.95}
右端のない行としてのすべての順序数のクラス $\mathbf{Ord}$。カラーの順順序数の集合 $S$ には最高値 $\sup S$ があり、順順序数 $\sup S + 1$ は $S$ の各要素の上にあります。列は各セットを過ぎても続きます。
:::

このパラドックスにはチェーザレ・ブラリ＝フォルティの名前があり、彼の1897年の論文にはこの種の議論が含まれている。この章の終わりの注記には、その論文が何を証明したか、そして議論がどのようにして現在の形になったかが記載されています。

::: proposition prop:wo-bounded (序数のセットは制限されています)
順順序数のクラスは、順順序数間に上限がある場合に正確にセットになります。
:::

::: proof
順序数のクラス $C$ がセットの場合、$\sup C$ は @prop:wo-sup による上限になります。 $C$ に上限 $\beta$ がある場合、$C$ の各要素は $\beta + 1$ 内にあり、$C = \{x \in \beta + 1 : x \in C\}$ は分離されたセットになります。
:::

::: lean prop:wo-bounded
:::

@sec:wo-countable では、命題を使用して、可算順序数がセットを形成することを示します。第 6 章では、それらから数えられない最初の順序数を構築します。

::: check chk:wo-burali-forti
1. $\omega + 3$は後継か限界か？ $\omega \cdot 2$ と $0$ はどうですか?
2. $S = \{\omega + n : n \in \omega\}$ の各要素の上にある順序数を指定します。 $\sup S$は$S$にありますか?
3. @thm:wo-burali-forti の証明はどこで分離を使用しますか?
:::
