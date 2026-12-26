---
title: 定義可能なサブセット
---

$A$ をセット $\{0, \{1\}\}$ とします。式 $y \in x$ はすべての $x, y \in A$ に対して false であるため、$0$ と $\{1\}$ は $(A, \in)$ では同じに見えます。式 $\varphi(x)$ は両方を選択するか、どちらも選択しません。しかし、数式が要素 $0$ についても語る場合、$x = 0$ は $\{0\}$ を選択し、その否定は $\{\{1\}\}$ を選択します。したがって、パラメーターなしで 2 つのサブセットが得られ、パラメーターが 1 つある場合は 4 つすべてが得られます。 F2 は、そのようなサブセットを [[definable-set|definable]] (@def:dfn-definable) と呼びます。今ではそれらを 1 つのセットにまとめています。

$A$ をセット、$\varphi$ を数式のコード、そして $a$ を、おそらく $x_0$ を除く $\varphi$ のすべての自由変数で定義された $A$ の値を伴う代入とします。割り当て $a$ に対して $a[0 \mapsto b]$ を書き込み、$x_0$ の値を $b$ に変更します。しましょう
$$ D(A, \varphi, a) = \{b \in A : (A, \in) \models \varphi[a[0 \mapsto b]]\} . $$ {#eq:cstr-d}

::: definition def:cstr-def (定義可能なパワーセット)
$A$をセットとします。 $A$ の **定義可能な冪集合** は次のとおりです。
$$ \operatorname{Def}(A) = \{D(A, \varphi, a) : \varphi \text{ is the code of a formula, and } a \text{ is an assignment as above}\} . $$
その要素は、$A$ のパラメーターを使用して $(A, \in)$ に対して定義可能な $A$ のサブセットです。
:::

これは ZF における 1 つの定義であり、スキーマではありません。その中の式はコード、つまり $V_\omega$ の集合であり、$(A, \in)$ の真実は、セクション 1.5 と同様、集合間の関係です。式の変数の範囲は $A$ であり、すべてのセットに及ぶことはありません。 @fig:cstr-def-step は 1 つのステップを示します。

::: figure fig:cstr-def-step {fig=f9-cstr-def-step width=0.95}
$A$ から $\operatorname{Def}(A)$、$A = V_3$ への 1 ステップ。パラメータ $y = 2$ を含む式 $x \in y$ は、$A$ の 2 つの要素を選択します。それらが形成するサブセットは、$\operatorname{Def}(A)$ の 1 つの要素です。
:::

$A = \emptyset$ の場合、サブセットは 1 つだけあり、$x_0 = x_0$ がそれを定義します。つまり、$\operatorname{Def}(\emptyset) = \{\emptyset\}$。次の命題には、私たちがいつも使用する事実が含まれています。

::: proposition prop:cstr-def-basic (最初のプロパティ)
$A$をセットとします。

1. $\operatorname{Def}(A) \subseteq \mathcal{P}(A)$、および$A \in \operatorname{Def}(A)$。
2. $X, Y \in \operatorname{Def}(A)$ の場合、$X \cup Y$、$X \cap Y$、および $A \setminus X$ は $\operatorname{Def}(A)$ にあります。
3. $A$ の各有限サブセットは $\operatorname{Def}(A)$ にあります。
4. $A$ が推移的である場合、$A \subseteq \operatorname{Def}(A)$ および $\operatorname{Def}(A)$ は推移的です。
:::

::: proof
パート 1 は @eq:cstr-d から明らかであり、$A$ の式は $x_0 = x_0$ です。パート 2 では、最初に自由変数の名前を変更し、2 つの式が $x_0$ のみを共有するようにします。次に、$\varphi \vee \psi$、$\varphi \wedge \psi$、および $\neg \varphi$ が 3 つのセットを定義します。パート 3 では、パラメータ $a_1, \dots, a_n$ を含む式 $x_0 = x_1 \vee \dots \vee x_0 = x_n$ が $\{a_1, \dots, a_n\}$ を定義し、$x_0 \ne x_0$ が $\emptyset$ を定義します。

パート 4 については、$a \in A$ とします。 $A$ は推移的であるため、$a = \{b \in A : b \in a\}$、およびパラメーター $a$ を含む式 $x_0 \in x_1$ がこのセットを定義します。つまり$a \in \operatorname{Def}(A)$。現在 $X \in \operatorname{Def}(A)$ であれば、$X \subseteq A \subseteq \operatorname{Def}(A)$ になります。したがって、$\operatorname{Def}(A)$ は推移的です。
:::

$\operatorname{Def}(A)$ 内の無限に多くのセットの和集合は、$\operatorname{Def}(A)$ 内に存在する必要はありません。 $V_\omega$ の各サブセットは有限セットの和集合であり、セクション 2.1 ではそれらのほとんどが定義できないことがわかりました。

## 有限集合

::: proposition prop:cstr-def-finite (有限集合)
$A$ を有限集合とする。

1. $\operatorname{Def}(A) = \mathcal{P}(A)$。
2. $A$ も推移的である場合、$A$ の各サブセットはパラメーターなしで $(A, \in)$ に対して定義できます。
:::

::: proof
パート 1 は @prop:cstr-def-basic のパート 3 です。パート 2 では、$A$ を空にしないようにします。 $\in$ 再帰により、各 $a \in A$ について、$a$ の $A$ にのみ当てはまるパラメーターなしの式 $\delta_a(v)$ が見つかります。 $v$の要素は、ある$b \in a$の$\delta_b$との集合であると書かれています。 $A$ は推移的であるため、$v$ は $a$ と同じ要素を持ち、したがって $v = a$ になります。セクション 1.9 では同じ式が使用されています。 $X \subseteq A$ の場合、式 $\delta_a(x_0)$ と $a \in X$ の論理和により、$X$ が定義されます。 $X = \emptyset$ の場合は、$x_0 \ne x_0$ を選択してください。
:::

セクションの最初の集合 $\{0, \{1\}\}$ は、パート 2 に推移集合が必要であることを示しています。推移集合では、$A$ 内の 2 つの異なる要素が異なる要素を持ち、式 $\delta_a$ はこれを使用します。 $\{0, \{1\}\}$ では、$\{1\}$ の要素 $1$ がありません。

::: example ex:cstr-delta ($V_3$ の数式 $\delta_a$)
$\delta_0(v)$: $\forall u\ u \notin v$ を取得します。次に、$\delta_1(v)$ は $\forall u\ (u \in v \leftrightarrow \delta_0(u))$ であるため、$v$ には空のセットのみが含まれます。同様に、$\delta_{\{1\}}(v)$ は $\forall u\ (u \in v \leftrightarrow \delta_1(u))$、$\delta_2(v)$ は $\forall u\ (u \in v \leftrightarrow \delta_0(u) \vee \delta_1(u))$ となります。すべての部分を書き出すと、$\delta_2$ には 4 つの量化子があります。セクション 2.1 の $2$ の式には 2 つあります。一般的な方法では、それぞれの場合に式が示されますが、最短のものは示されません。
:::

## 操作は絶対です

セクション 2.5 では、2 つの宇宙の構築を比較します。このためには、各ステップについて彼らが同意する必要があります。べき乗セットにはこの特性がありません。可算推移モデル $M$ には、$\omega$ の可算数のサブセットしかありません。定義可能な冪集合にはそれが備わっています。

::: proposition prop:cstr-def-absolute (定義可能なパワーセットは絶対的です)
$M$ を、累乗集合公理を持たない ZF の公理が真である推移クラスとする。 $A \in M$ の場合は、$\operatorname{Def}(A) \in M$、$\operatorname{Def}^M(A) = \operatorname{Def}(A)$ となります。
:::

::: proof
$A \in M$ とし、@def:cstr-def のようにコードと割り当てのすべてのペア $(\varphi, a)$ の集合を $S$ とします。 @prop:absm-recursive-notions のパート 4 を使用します。コードのセットと割り当てのセットは $M$ にあり、$M$ と $\mathbf{V}$ でも同じです。 $(A, \in) \models \varphi[a]$ の関係も同様です。コードの自由変数は、同じ種類のコードの再帰によって与えられます。したがって、$S \in M$ および $M$ は、$S$ の定義を正しく読み取ります。

$(\varphi, a) \in S$ の場合、セット $D(A, \varphi, a)$ は $M$ で分離されて $M$ になります。 @eq:cstr-d の式は、各 $b \in A$ の $M$ と $\mathbf{V}$ で同じ真理値を持ちます。したがって、$M$ は同じセット $D(A, \varphi, a)$ を計算します。 $M$に置き換えることにより、セット$S$に適用され、セット
$$ \{D(A, \varphi, a) : (\varphi, a) \in S\} $$
$M$にあります。それは $\operatorname{Def}(A)$ であり、$M$ が $\operatorname{Def}(A)$ と呼ぶものでもあります。
:::

$M = \mathbf{V}$ の場合、証明は $\operatorname{Def}(A)$ が集合であり、それに対するべき集合公理が必要ないことを示しています。証明では、@rem:absm-finite-list のように、有限個の公理のみを使用します。

::: remark rem:cstr-true-omega (どの式ですか?)
十分に根拠がない集合論のモデルでは、誤った自然数が含まれる可能性があります (セクション 1.7)。さらに、符号の自然数が間違っている「式」もあり、その $\operatorname{Def}(A)$ には、真の式が定義しないセットが含まれる可能性があります。命題のような推移的 $M$ には、真の $\omega$ と真の $V_\omega$ が含まれます。したがって、そのコードは、私たちが書くことができる数式のコードです。
:::

::: pitfall
$\operatorname{Def}(A)$ の「定義可能」は、セット $A$ にわたって定義可能であることを意味します。 2.1 節の集合 $D$ は、$V_\omega$ に関する集合論の公式で記述されており、$\operatorname{Def}(V_\omega)$ にはありません。パラメータは役に立ちません。 @prop:cstr-def-finite の証明における $\delta_a$ の再帰は、$V_\omega$ でも機能します。各 $a \in V_\omega$ は $\delta_a$ との唯一のセットであるため、パラメータ $a$ の代わりに $\delta_a$ を書くことができます。 「定義可能」と書かれている場合は、どの構造でどのパラメータを使用するかを尋ねてください。
:::

::: check chk:cstr-definable
1. $\operatorname{Def}(\{\emptyset\})$ と $\operatorname{Def}(\operatorname{Def}(\{\emptyset\}))$ を見つけます。
2. セット $\{0, 1, \{1\}\}$ の場合は、すべての部分を書き出した状態で $\delta_{\{1\}}$ を書き込みます。量化子はいくつありますか?
3. $A$ を無限大とします。 $A$ の各サブセットは $\operatorname{Def}(A)$ で有限の補数を持ちますか?
4. @prop:cstr-def-absolute の証明は $M$ のどこで置換を使用しますか?
:::
