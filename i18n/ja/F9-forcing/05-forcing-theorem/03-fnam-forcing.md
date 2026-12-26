---
title: 強制的な関係
---

$\dot{c}$ を、セクション 5.2 のポーズセット $\operatorname{Fn}(\omega, 2)$ の新しい数値セットの名前とします。条件 $p = \{(0, 1), (3, 0)\}$ がフィルター $G$ に含まれており、他には何も含まれていないことがわかります。 $c = \dot{c}_G$ について何を知っていますか?

関数 $g = \bigcup G$ は $p$ を拡張するため、$0 \in c$ と $3 \notin c$ であることがわかります。 $5 \in c$かどうかはわかりません。 $p$ と $\{(5, 1)\}$ の汎用フィルターと、$p$ と $\{(5, 0)\}$ の汎用フィルターがあります。しかし、$c$ が無限であることはご存知でしょう。各$m$のセット
$$ D_m = \{q \in \mathbb{P} : q(n) = 1 \text{ for some } n \ge m \text{ in the domain of } q\} $$
は $M$ にあり、密度が高いため、すべての汎用フィルターがこれに適合します。

## 定義

::: definition def:fnam-forces (強制的な関係)
$M$ を ZFC の可算推移モデルとし、$\mathbb{P} \in M$ を強制法ポーズセットとします。 $\varphi(x_1, \dots, x_n)$ を集合論の式、$\tau_1, \dots, \tau_n \in M^{\mathbb{P}}$、$p \in \mathbb{P}$ とします。 $p$ は $\varphi(\tau_1, \dots, \tau_n)$ を *強制法* し、次のように書きます。
$$ p \Vdash \varphi(\tau_1, \dots, \tau_n) , $$
$p \in G$ を使用した $M$ 上の $\mathbb{P}$ 上の各汎用フィルター $G$ の $M[G]$ で $\varphi((\tau_1)_G, \dots, (\tau_n)_G)$ が true の場合。条件とステートメントの間のこの関係は **強制法関係** です。 $p$ がステートメントを強制法するか、その否定を強制法する場合、$p$ はステートメントを「決定」すると言います。
:::

名前のリストについては $\bar{\tau}$ と書き、値のリストについては $\bar{\tau}_G$ と書きます。変数の代わりに名前を使用した式 $\varphi(\bar{\tau})$ は、*強制法言語*のステートメントです。モデルやポーズが不明瞭な場合は、$\Vdash_{M, \mathbb{P}}$と書きます。

この定義は、$p$ を含むすべての汎用フィルターについて説明します。 $M$ は可算なので、少なくとも 1 つ (@cor:fpos-generic-exists) 存在します。したがって、フィルターがないという理由で、条件によってステートメントが強制法されることはありません。

::: example ex:fnam-cohen-forces (What a condition of Fn(ω, 2) forces)
上記のように $p = \{(0, 1), (3, 0)\}$ とします。すると、$p$ は $\check{0} \in \dot{c}$ と $\check{3} \notin \dot{c}$ を強制法し、$\check{5} \in \dot{c}$ を決定しません。 「$\dot{c}$は無限大」を強制法します。この最後のステートメントは $p$ を必要としないため、$\mathbb{1}$ もそれを強制法します。

*$\mathbb{1}$ が決定しないステートメント* ステートメント $\check{0} \in \dot{c}$ は、$M[G]$ では $\{(0, 1)\} \in G$ の場合は true、$\{(0, 0)\} \in G$ の場合は false になります。なので$\mathbb{1}$では決まりません。ただし、ドメイン内の $0$ を含む条件のセットが密であるため、各汎用フィルターには 2 つの条件のうちの 1 つが含まれています。したがって、各汎用フィルターがステートメントを決定します。

*古いセットに関する説明* 各 $x \in M$ について、$c \notin M$ 以降、最大の条件により $\dot{c} \ne \check{x}$ が強制法されます。
:::

## 最初のルール

一部のルールは定義からすぐに導かれ、定理は必要ありません。

::: lemma lem:fnam-forces-rules (最初のルール)
$p, q \in \mathbb{P}$、$\varphi, \psi$ を式とし、文字 $\tau$、$\bar{\tau}$ を $M^{\mathbb{P}}$ の名前を表します。

1. $q \le p$ と $p \Vdash \varphi(\bar{\tau})$ の場合は、$q \Vdash \varphi(\bar{\tau})$。
2. $\varphi(\bar{\tau})$ と $\neg \varphi(\bar{\tau})$ の両方を強制法する条件はありません。
3. $p \Vdash \varphi(\bar{\tau})$ および $p \Vdash \psi(\bar{\tau})$ の場合に限り、$p \Vdash \varphi(\bar{\tau}) \wedge \psi(\bar{\tau})$。
4. 各 $\tau \in M^{\mathbb{P}}$ が $p \Vdash \varphi(\tau, \bar{\tau})$ の場合に限り、$p \Vdash \forall x\, \varphi(x, \bar{\tau})$。
5. $p$ がいくつかのステートメントを強制法し、$\psi(\bar{\tau})$ がロジックに従ってそれらのステートメントに従う場合、$p \Vdash \psi(\bar{\tau})$ になります。
6. $\varphi(\bar{x})$ を $\Delta_0$ 式とし、$\bar{x}$ を $M$ に設定します。 $\varphi(\bar{x})$ が true の場合、$\mathbb{1} \Vdash \varphi(\check{\bar{x}})$ になります。 false の場合は、$\mathbb{1} \Vdash \neg \varphi(\check{\bar{x}})$ です。
:::

::: proof
*パート 1.* $q$ を含むフィルターには $p$ が含まれます。 *パート 2.* $p \in G$ には汎用フィルター $G$ があり、$M[G]$ では 2 つのステートメントのうち 1 つだけが true になります。 *パート 3 と 5。* $M[G]$ の論理積は、両方の部分が true であり、true ステートメントの論理的結果が true である場合にのみ true になります。 *その 4.* $M[G]$ の要素は、$\tau_G$ と $\tau \in M^{\mathbb{P}}$ の値です。したがって、$M[G]$ では、すべての $\varphi(\tau_G, \bar{\tau}_G)$ が true である場合にのみ、$\forall x\, \varphi(x, \bar{\tau}_G)$ が true になります。 *パート 6.* $M$ と $M[G]$ は推移的であり、$\Delta_0$ の式は両方とも絶対的です (@thm:absm-delta-zero)。名前 $\check{x}$ の値は $x$ です。
:::

パート 6 では、$\check{\bar{x}}$ が正規名のリストです。たとえば、$M$ の $x \in y$ の場合は、$\mathbb{1} \Vdash \check{x} \in \check{y}$ になります。

$\wedge$ と $\forall$ のルールは期待どおりです。 $\vee$ のルールはそうではありません。

::: pitfall
$p$ が $\varphi \vee \psi$ を強制法する場合、$p$ は $\varphi$ または $\psi$ を強制法する必要はありません。 $\operatorname{Fn}(\omega, 2)$ の条件 $\mathbb{1}$ は、「$\check{0} \in \dot{c}$ または $\check{0} \notin \dot{c}$」を強制法し、どちらの部分も強制法しません。同様に、「$p$ は $\varphi$ を強制法しない」は、「$p$ は $\neg \varphi$ を強制法する」よりも弱いです。
:::

## このメソッドに必要な 2 つの事実

$M[G]$ で分離を証明したいとします。 $A = \{n \in \omega : \varphi(n) \text{ is true in } M[G]\}$にしましょう。 $M$ の $A$ の名前が必要です。良い試みは、
$$ \dot{A} = \{(\check{n}, p) : n \in \omega,\ p \in \mathbb{P},\ p \Vdash \varphi(\check{n})\} . $$
2 つのことが当てはまります。

*真実。* $n \in A$ の場合、$\check{n}$ のエントリがカウントされる必要があります。したがって、$\varphi(\check{n})$ を強制法する条件 $p \in G$ が存在する必要があります。言葉で言えば、$M[G]$ で真であることは、$G$ の条件によって強制法されます。

*定義可能性* セット $\dot{A}$ は $M$ の要素である必要があります。したがって、$M$ の人は、関係 $p \Vdash \varphi(\check{n})$ を定義できなければなりません。

@fig:fnam-truth は最初の事実を示します。どちらの事実も定義からは明らかではありません。 $M[G]$ の真実は、無限の情報である $G$ のすべてに依存し、$p$ は単一の条件です。 $\Vdash$ の定義は、$M$ 上のすべての汎用フィルターについて述べており、これらのフィルターは $M$ にはありません。

::: figure fig:fnam-truth {fig=f9-fnam-truth width=0.72}
最初の事実。フィルタ $G$ は、0 と 1 の有限シーケンスのポーズセット内の色付きのパスです。ステートメント $\varphi$ は、影付きの部分の条件によって強制法されます。 $M[G]$ もそうですが、理由は $G$ の 1 つの条件 $p$ です。 $p$ 以下では、このステートメントは他の各汎用フィルターにも当てはまります。
:::

次のセクションでは、2 番目のリレーション $p \Vdash^* \varphi$ を定義します。条件と名前についてのみ話しているため、$M$ で読むことができます。セクション 5.5 は、2 つの関係が同じであることを証明します。

::: check chk:fnam-forcing
1. $\{(0, 1), (1, 1)\}$ はどのステートメントを決定しますか: $\check{1} \in \dot{c}$; "$\dot{c}$ には少なくとも 2 つの要素があります"; $\check{2} \in \dot{c}$; $\dot{c} = \check{\omega}$?
2. $\mathbb{P} = \{\mathbb{1}, a, b\}$ と $\tau = \{(\emptyset, a)\}$ とします。どの条件が $\tau = \check{0}$ を強制法し、どの条件が $\tau = \check{1}$ を強制法しますか?
3. 定義を使用して表示します: $p \Vdash \varphi$ および $q \Vdash \neg \varphi$ の場合は、$p \perp q$。
:::
