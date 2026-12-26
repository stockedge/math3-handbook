---
title: 数式の帰納と再帰
---

最後のセクションの証明はすべて同じ方法で行われました。原子式を確認し、主張が $\psi$ から $\neg \psi$ に、そして $\psi$ と $\chi$ から $(\psi \circ \chi)$ に渡されることを示します。このセクションでは、そのパターンを証明の原則とします。そのパートナーは定義の原則です。すべての式で関数を定義するには、原子式でその値を指定し、$\neg \psi$ と $(\psi \circ \chi)$ の値が各部分の値からどのように得られるかを示します。 @sec:plf-valuations の式の真理値は、この方法で定義する最初の関数です。

## 数式の帰納法

::: theorem thm:plf-induction-formulas (数式の帰納法)
$P$ を数式のプロパティとします。次のように仮定します。

1. $P(\alpha)$ は各原子式 $\alpha$ に当てはまります。
2. 各式 $\psi$、$P(\psi)$ の場合は $P(\neg \psi)$。
3. すべての式 $\psi$ と $\chi$、および各バイナリ結合 $\circ$、$P(\psi)$ と $P(\chi)$ の場合は $P((\psi \circ \chi))$。

すると、各式 $\varphi$ に対して $P(\varphi)$ が成り立ちます。
:::

::: proof
$Q(n)$ が、長さ $n$ の各式 $\varphi$ に対して $P(\varphi)$ が成り立つとします。すべての $n \geq 1$ に対して $Q(n)$ を強帰納法 (@thm:strong-induction) によって証明します。 $\varphi$ の長さを $n$ とし、すべての $m < n$ について $Q(m)$ と仮定します。 @lem:plf-forms とは、$\varphi$ がアトミック、または $\neg \psi$、または $(\psi \circ \chi)$ であり、$\psi$ および $\chi$ は $\varphi$ より短くなります。最初のケースでは、仮定 1 により $P(\varphi)$ が与えられます。他のケースでは、仮説は $P(\psi)$ および $P(\chi)$ を与え、仮定 2 または 3 は $P(\varphi)$ を与えます。
:::

::: lean thm:plf-induction-formulas
:::

この定理を使用した証明は、**公式の帰納法**による証明です。仮定 1 は基本ケースで、仮定 2 と 3 は帰納的ステップであり、式を構築する方法ごとに 1 つあります。 @lem:plf-parenthesis-count の証明は 1 つで、長さの帰納法として書かれていました。

::: example ex:plf-length (式の長さ)
$\varphi$ にバイナリ接続詞が $b$ 回発生し、$\neg$ が $m$ 回発生するとします。 $\varphi$ には原子式が $b + 1$ 回発生し、長さが $4b + m + 1$ であることを証明します。

ベースケース。アトミック式には $b = m = 0$ があり、アトミックの出現数は 1 つ、長さは 1 です。

$\neg$のステップ。 $\psi$ に $b$ のバイナリ結合子と $m$ の否定がある場合、$\neg \psi$ には $b$ と $m + 1$ があります。 $\psi$ と同じアトミックオカレンス ($b + 1$) があり、長さは $(4b + m + 1) + 1 = 4b + (m + 1) + 1$ です。

$\circ$のステップ。 $\psi$ に $b_1$ と $m_1$ があり、$\chi$ に $b_2$ と $m_2$ があるとします。次に、$(\psi \circ \chi)$ には $b = b_1 + b_2 + 1$ と $m = m_1 + m_2$ があります。その原子出現数は $(b_1 + 1) + (b_2 + 1) = b + 1$ で、長さは $(4b_1 + m_1 + 1) + (4b_2 + m_2 + 1) + 3 = 4b + m + 1$ です。
:::

## 数式の再帰

式の帰納的定義は、各原子式に値を与え、各接続詞にルールを与えます。 F1 の再帰定理 (@thm:recursion-theorem) は、後続の 1 回の演算によって 0 から構築される自然数に対しても同じことを行います。数式は、1 つの引数を持つ 1 つと 2 つの引数を持つ 4 つの 5 つの演算によって、多くの基本的な数式から構築されます。

::: theorem thm:plf-recursion-formulas (数式の再帰)
$X$をセットとします。 $a$ を原子式から $X$ への関数とし、$g_\neg \colon X \to X$ とし、各バイナリ結合 $\circ$ を $g_\circ \colon X \times X \to X$ とします。次に、$X$ への数式から関数 $F$ が 1 つだけ存在し、すべての数式 $\psi$、$\chi$、および各バイナリ結合 $\circ$ に対して、
$$ F(\alpha) = a(\alpha) \text{ for } \alpha \text{ atomic}, \qquad F(\neg \psi) = g_\neg(F(\psi)), \qquad F((\psi \circ \chi)) = g_\circ(F(\psi), F(\chi)) . $$ {#eq:plf-recursion}
:::

::: proof
ユニークさ。 $F$ と $F'$ の両方が @eq:plf-recursion を満たすようにします。式の帰納法により、それぞれの $\varphi$ に対して $F(\varphi) = F'(\varphi)$ となります。二人は原子式に関して $a$ に同意します。 $\psi$ と $\chi$ が一致する場合、方程式は $\neg \psi$ と $(\psi \circ \chi)$ に同じ値を与えます。

存在。各 $n \geq 1$ に対して、$F_{n}$ が $F_{n-1}$ を拡張するように、それらの式の @eq:plf-recursion を満たす、最大 $n$ の長さの式に対して関数 $F_n$ を定義します。長さ 1 の式は原子的なものなので、$F_1 = a$ とします。 $F_{n-1}$ の場合、$\varphi$ の長さを $n \geq 2$ とします。 @thm:plf-unique-readability とは、$\varphi$ は、ちょうど 1 つの $\psi$ の場合は $\neg \psi$、またはちょうど 1 つのトリプル $\psi$、$\circ$、$\chi$ の場合は $(\psi \circ \chi)$ であり、これらの部分は $\varphi$ よりも短くなります。したがって、最初のケースでは $F_n(\varphi) = g_\neg(F_{n-1}(\psi))$ を設定し、2 番目のケースでは $F_n(\varphi) = g_\circ(F_{n-1}(\psi), F_{n-1}(\chi))$ を設定できます。短い式では $F_n = F_{n-1}$ とします。ここで、$\varphi$ の長さの $n$ に対して $F(\varphi) = F_n(\varphi)$ を定義します。 $F_n$は相互に拡張しているため、$F$は@eq:plf-recursionを満たします。
:::

::: lean thm:plf-recursion-formulas
:::

独特の可読性は、存在証明で一度使用されましたが、それがすべてのポイントです。 $\varphi$ の部分は一意でなければなりません。そうしないと、「部分の値」は意味を持ちません。次の例は、これがないと何が問題になるかを示しています。

::: example ex:plf-recursion-fails (失敗する再帰)
括弧なしで文字列を構築します。各変数は 1 つであり、$\sigma$ と $\tau$ がそのような文字列である場合、$\sigma \wedge \tau$ と $\sigma \vee \tau$ も同様です。 $F(p) = 1$、$F(q) = 1$、$F(r) = 0$、$F(\sigma \wedge \tau) = \min(F(\sigma), F(\tau))$、および $F(\sigma \vee \tau) = \max(F(\sigma), F(\tau))$ によって値 $F$ を定義してみます。文字列 $p \vee q \wedge r$ は、$\sigma = p$ と $\tau = q \wedge r$ を組み合わせた $\sigma \vee \tau$ であるため、$F$ は $\max(1, 0) = 1$ を与える必要があります。また、$\sigma = p \vee q$ と $\tau = r$ を組み合わせた $\sigma \wedge \tau$ であるため、$F$ は $\min(1, 0) = 0$ を与える必要があります。両方の方程式を満たす関数はありません。
:::

この種の定義は、*式の再帰* による定義です。この本全体を通して使用する 3 つを次に示します。

::: definition def:plf-subformula (部分式、長さ、深さ、変数)
$\varphi$ の **部分式** のセット $\operatorname{Sub}(\varphi)$ は再帰によって定義されます。
$$ \operatorname{Sub}(\alpha) = \{\alpha\}, \quad \operatorname{Sub}(\neg \psi) = \{\neg \psi\} \cup \operatorname{Sub}(\psi), \quad \operatorname{Sub}((\psi \circ \chi)) = \{(\psi \circ \chi)\} \cup \operatorname{Sub}(\psi) \cup \operatorname{Sub}(\chi) . $$
*深さ* $d(\varphi)$ は、$d(\alpha) = 0$、$d(\neg \psi) = d(\psi) + 1$、および $d((\psi \circ \chi)) = \max(d(\psi), d(\chi)) + 1$ によって定義されます。 $\varphi$の変数の集合$\operatorname{var}(\varphi)$は、$\operatorname{var}(p) = \{p\}$、$\operatorname{var}(\bot) = \varnothing$、$\operatorname{var}(\neg \psi) = \operatorname{var}(\psi)$、$\operatorname{var}((\psi \circ \chi)) = \operatorname{var}(\psi) \cup \operatorname{var}(\chi)$で定義されます。
:::

::: lean def:plf-subformula
:::

これらはそれぞれ @thm:plf-recursion-formulas のインスタンスです。 $\operatorname{Sub}$ の場合、セット $X$ はすべての有限セットの式と $g_\circ(A, B) = \{(\psi \circ \chi)\} \cup A \cup B$ のセットです。この $g_\circ$ は $\psi$ と $\chi$ にも依存しており、ペアの値を持つ定理はこのケース (@exr:plf-recursion-parts) をカバーします。ツリーでは、$\varphi$ の部分式は各ノードに 1 つずつのサブツリーの文字列であり、深さはルートからリーフまでの最長パスの長さです。前と同様に、長さはシンボルの数です。 @ex:plf-length では再帰によっても与えられます。

::: example ex:plf-subformulas (数式の部分式)
$\varphi = (\neg (p \wedge q) \leftrightarrow (\neg p \vee \neg q))$ にしましょう。 @fig:plf-subformulas のツリーには 10 個のノードがあり、各ノードは部分式を与えます。変数 $p$ と $q$ はそれぞれ 2 つの葉にラベルを付けるため、$\varphi$ には 8 つの部分式があります。
$$ \varphi, \quad \neg (p \wedge q), \quad (p \wedge q), \quad (\neg p \vee \neg q), \quad \neg p, \quad \neg q, \quad p, \quad q . $$
深さは3、長さは16、$\operatorname{var}(\varphi) = \{p, q\}$です。
:::

::: figure fig:plf-subformulas {fig=f2-plf-subformulas width=0.9}
$(\neg (p \wedge q) \leftrightarrow (\neg p \vee \neg q))$ のツリー。各ノードは、そのサブツリーが与える部分式によってラベル付けされます。影付きのサブツリーはサブ式 $\neg (p \wedge q)$ です。葉 $p$ と $q$ はそれぞれ 2 回出現するため、10 個のノードから 8 つの部分式が得られます。
:::

定義された関数についての証明は、式の帰納法によって行われます。たとえば、$\psi \in \operatorname{Sub}(\varphi)$ の場合は、$\operatorname{Sub}(\psi) \subseteq \operatorname{Sub}(\varphi)$ となります。 $\psi$ を修正し、$\varphi$ で帰納法によって「$\psi \in \operatorname{Sub}(\varphi)$ は $\operatorname{Sub}(\psi) \subseteq \operatorname{Sub}(\varphi)$ を暗黙的に示す」という主張を証明します。アトミック $\varphi$、$\psi = \varphi$ の場合。 $\varphi = \neg \varphi_1$ の場合は、$\psi = \varphi$ または $\psi \in \operatorname{Sub}(\varphi_1)$ のいずれか。 2 番目のケースでは、仮説により $\operatorname{Sub}(\psi) \subseteq \operatorname{Sub}(\varphi_1) \subseteq \operatorname{Sub}(\varphi)$ が得られます。バイナリケースも同様です。

F4 が説明しているように、Leanでは、@eq:plf-recursion の方程式が帰納型の定義として当てはまります。文字列の場合、上記の定理が成り立ちます。

::: check chk:plf-induction
1. $((p \to q) \to (\neg p \vee r))$ の部分式を列挙し、その深さと長さを与えます。
2. $(\neg (p \vee q) \leftrightarrow (\neg p \wedge \neg q))$ の @ex:plf-length を確認してください。
3. 再帰により、$\varphi$ 内の $\neg$ の出現数 $n(\varphi)$ を定義します。
:::
