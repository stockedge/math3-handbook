---
title: ジャンプ
---

集合の対角線 c.e. $A$ では、$A$ よりも難しいセットが得られます。

::: definition def:ahier-jump (チューリングジャンプ)
セット $A$ の **チューリング ジャンプ**は $A' = \{ e : \varphi^A_e(e) \downarrow \}$ です。その反復は $A^{(0)} = A$ と $A^{(n + 1)} = (A^{(n)})'$ です。特に、$\emptyset^{(n)}$ は空セットの $n$ 番目のジャンプであり、$\emptyset'' = \emptyset^{(2)}$ です。
:::

::: lean def:ahier-jump
:::

オラクル $\emptyset$ の場合、すべての答えは「いいえ」なので、オラクル プログラムは通常のプログラムとして動作します。

::: proposition prop:ahier-empty-jump ($\emptyset'$ is $K$) {lean="none: the proof needs a universal oracle machine, which this library has not stated yet"}
$\emptyset' \le_1 K$と$K \le_1 \emptyset'$。
:::

::: proof
Oracle プログラム $e$ を指定すると、各 $\mathrm{ask}(r, k)$ を $\mathrm{dec}(z, k)$ に置き換え、プログラムが使用しないレジスター $z \ne 1$ に置き換えます。その後、$R_z$ は $0$ のままになるため、$\mathrm{ask}(r, k)$ がオラクル $\emptyset$ で行うように、新しい命令は $k$ にジャンプします。新しいプログラム $P_{e^*}$ は、オラクル $\emptyset$ を使用してプログラム $e$ として実行され、$e \mapsto e^*$ は計算可能です。ということで$e \in \emptyset' \iff \varphi_{e^*}(e) \downarrow$。 s-m-n 定理とパディング (@prop:halt-padding) により、すべての $y$ に対して $\varphi_{h(e)}(y) \simeq \varphi_{e^*}(e)$ を含む単射計算可能な $h$ が存在します。次に$e \in \emptyset' \iff h(e) \in K$。逆に、$d^\circ$ を同じ命令でプログラム $d$ にし、Oracle プログラムとして読み取ります。何も尋ねることはなく、$d \mapsto d^\circ$ は計算可能です。したがって、$d \in K \iff \varphi^\emptyset_{d^\circ}(d) \downarrow$、および Oracle プログラムの s-m-n 定理とパディングにより、同様に $K \le_1 \emptyset'$ が得られます。
:::

Go 関数 `Plain` はこの置換を行います。オラクル プログラム $0, \dots, 19999$ と入力 $0$、$1$、および $2$ では、2 つの実行は $300$ ステップで一致します。

::: theorem thm:ahier-jump (Jump theorem) {lean="none: the proof needs a universal oracle machine, which this library has not stated yet"}
すべてのセット $A$:

1. $A'$ は c.e.です。 $A$で;
2. $A'$ は $A$ では計算できないため、$A <_T A'$;
3. セット $B$ は c.e.です。 $B \le_1 A'$ の場合に限り、$A$ で。
:::

::: proof
1. ユニバーサル オラクル プログラムは、オラクル $A$ を使用して $(e, e)$ 上で実行されますが、$A'$ で正確に停止します。
2. $\chi_{A'} = \varphi^A_d$の場合、Oracleは入力$e$で$p$をプログラムして$\varphi^A_d(e)$を計算させ、$1$の場合はループし、$0$の場合は停止します。次に、$p \in A' \iff \varphi^A_p(p) \downarrow \iff \varphi^A_d(p) = 0 \iff p \notin A'$、@thm:halt-halting のように矛盾します。一方、$A \le_1 A'$: s-m-n 定理とパディングにより、$g(x)$ を、その入力を無視し、$x \in A$ かどうかを尋ね、YES で停止し、$g$ 単射詞を使用して NO でループするオラクル プログラムとします。次に$g(x) \in A' \iff x \in A$。ということで$A <_T A'$。
3. $f$ が $B$ を $A'$ に削減すると、パート 1 のプログラムが $f(x)$ で停止したときと正確に $x \in B$ になります。逆に$B = W^A_c$とします。 s-m-n 定理とパディングにより、すべての $y$ に対して $\varphi^A_{f(x)}(y) \simeq \varphi^A_c(x)$ となる単射的計算可能な $f$ が存在します。プログラム $f(x)$ はその入力を無視します。次に$f(x) \in A' \iff \varphi^A_{f(x)}(f(x)) \downarrow \iff x \in B$。
:::

$A = \emptyset$ のパート 3 では、$K$ が @prop:ahier-empty-jump を介して $\Sigma_1$ 完全であると再度述べています。

::: proposition prop:ahier-jump-monotone (The jump is monotone) {lean="none: the proof needs a universal oracle machine, which this library has not stated yet"}
$A \le_T B$の場合は$A' \le_1 B'$。したがって、$A \equiv_T B$ は $A' \equiv_T B'$ を意味します。
:::

::: proof
$A'$ は c.e.です。 @thm:ahier-jump のパート 1 による $A$ では、c.e. @prop:ahier-preorder のパート 3 による $B$ 。 @thm:ahier-jump のパート 3 は $A' \le_1 B'$ になります。
:::

したがって、$\emptyset <_T \emptyset' <_T \emptyset'' <_T \cdots$、次のセクションでは、これらのジャンプを階層内に配置します。

::: check chk:ahier-jump
1. $\emptyset'$ は c.e.ですか? $\emptyset''$ は c.e.ですか?
2. $A$ が決定可能な場合、$A'$ から $\equiv_T$ までは何ですか?
3. $A \le_m B$ は $A' \le_m B'$ を意味しますか?
:::
