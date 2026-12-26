---
title: 枢機卿は失われません
---

$G$ を、$M$ ではなく $\operatorname{Fn}(\omega \times \omega, 2)$ で行 $g_0, g_1, \dots$ を持つジェネリックとする。各 $n$ について、$f(n)$ を行 $n$ の最初の $1$ の列とします。 $M$ の人は $f: \omega \to \omega$ という関数を知ることはできません。しかし、この人は $f(3)$ について何と言えるでしょうか?条件 $p = \{((3, 0), 0), ((3, 1), 0), ((3, 4), 1)\}$ が $G$ にある場合、$f(3)$ は $2$、$3$、または $4$ になります。これらは、$p$ 以下の条件で許可される値です。したがって、$M$ には $f(3)$ の *可能な値のセット* があり、$n$ ごとにそのようなセットが 1 つあります。セットのリスト全体は $M$ にありますが、$f$ にはありません。

## 可能な値が少ない

ここで、$f$ を $M$ のセット間の $M[G]$ 内の任意の関数とします。ポセットの $M$ に ccc がある場合、可能な値の各セットは数えられます。これが次の補題の内容であり、@fig:cnch-approximation がそれを示しています。

::: figure fig:cnch-approximation {fig=f9-cnch-approximation width=0.9}
新しい関数 $f$ と $M$ でのその近似。各点 $a$ には、可能な値の可算集合 $F(a)$ が立っています。関数 $F$ は $M$ にあります。 $f$ のグラフは各セットから 1 つの要素を取得し、$M[G]$ だけがどの要素を知っているかを知っています。
:::

::: lemma lem:cnch-approximation (可算近似)
$\mathbb{P} \in M$ に $M$ の ccc を持たせ、$G$ を $M$ ではなく $\mathbb{P}$ 上で汎用的にします。 $A, B \in M$ とし、$f \in M[G]$ を $A$ から $B$ までの関数とします。次に、ドメイン $A$ を持つ関数 $F \in M$ があり、各 $a \in A$ について次のようになります。

1. $f(a) \in F(a) \subseteq B$、および
2. $F(a)$ は $M$ で数えられます。
:::

::: proof
$\dot{f} \in M^{\mathbb{P}}$ を $\dot{f}_G = f$ の名前にします。 @thm:fnam-truth によって、「$\dot{f}$ は $\check{A}$ から $\check{B}$ への関数である」ことを強制法する $p \in G$ があります。 $a \in A$の場合は
$$ F(a) = \{b \in B : \text{some } q \le p \text{ forces } \dot{f}(\check{a}) = \check{b}\} . $$ {#eq:cnch-possible}
@thm:fnam-definability とは、$M$ での定義です。つまり、$F \in M$。

*正しい値がそこにあります。* $b = f(a)$ とします。一部の $r \in G$ は $\dot{f}(\check{a}) = \check{b}$ を強制法します。 $q \in G$ を $p$ と $r$ の共通拡張子とします。次に、$q \le p$、$q$ は $\dot{f}(\check{a}) = \check{b}$ を強制法します。つまり$b \in F(a)$。

※値が少ないです※ $M$で作業しております。 $a \in A$ を修正し、各 $b \in F(a)$ に対して、$\dot{f}(\check{a}) = \check{b}$ を強制法する条件 $q_b \le p$ を選択します。 $b \ne b'$にしましょう。 $q_b$ と $q_{b'}$ の共通拡張では、関数 $\dot{f}$ が $\check{a}$ で 2 つの異なる値を持つことが強制法されます。ということで$q_b \perp q_{b'}$。したがって、$q_b$ はペアごとに異なり、$\{q_b : b \in F(a)\}$ はアンチチェーンです。 cccで数えられます。したがって、$F(a)$ は可算です。
:::

フィルタ $G$ は、$p$ を選択した場合にのみ発生します。その後、すべてが $M$ で行われます。

::: example ex:cnch-approximation (CCC ありとなし)
このセクションの冒頭の関数 $f$ では、空の条件によって $\dot{f}$ が関数であることが強制法され、各 $n$ に対して $F(n) = \omega$ が残ります。補題が示すように、これは可算集合です。

ここで、$g$ を、$\operatorname{Fn}(\omega, \omega_1^M)$ によって与えられる $\omega$ から $\omega_1^M$ へのマップとします。各条件 $p$ は有限であるため、ほぼすべての $n$ に対して $g(n)$ が開いたままになります。これらの $n$ の場合、可能な値のセットは $\omega_1^M$ の全体です。補題にあるように $F$ がある場合、$\omega_1^M$ は集合 $F(n)$ の和集合になります。 $M$ では、これは可算セットの可算和集合ですが、これは不可能です。したがって、このポーズの補題は false です。 @prop:cnch-cccのパート2によるcccなしです。
:::

## カージナルスと共同ファイナリティは残留

$M[G]$ に $\omega$ から $\omega_1^M$ へのマップがあったとします。補題を使用すると、$\omega_1^M$ は可算多くのセット $F(n)$ の和集合となり、それぞれは $M$ で可算可能となり、これらのセットのファミリーは $M$ になります。 $M$ は可算集合の可算和集合が可算であることを知っているので、これは不可能です。定理の証明は、すべての通常の基数に対するこの議論です。

::: theorem thm:cnch-ccc-cardinals (CCC プリザーブ枢機卿のポーズ)
$\mathbb{P} \in M$ に $M$ の ccc を持たせ、$G$ を $M$ ではなく $\mathbb{P}$ 上で汎用的にします。

1. 各極限順序 $\lambda \in M$ について、$\lambda$ の共終性は $M$ と $M[G]$ で同じです。
2. $M$ と $M[G]$ は同じ基数を持ち、各順序数 $\alpha \in M$ は $\omega_\alpha^{M[G]} = \omega_\alpha^M$ になります。
:::

::: proof
*ステップ 1: $M$ の正則不可算基数 $\kappa$ は、$M[G]$ でも正則です。* $\delta < \kappa$ とし、$f \in M[G]$ を $\delta$ から $\kappa$ までの関数とします。 $f$ が $\kappa$ で有界であることを示します。 $F \in M$ を @lem:cnch-approximation と同様に、$A = \delta$ および $B = \kappa$ とします。 $M$で働いています。各 $a < \delta$ のセット $F(a)$ は、$\kappa$ の可算サブセットです。 $\operatorname{cf} \kappa = \kappa > \omega$ なので、@lem:cof-bounded によって制限されます。 $h(a) < \kappa$ をすべての要素の最小順順序数とします。セット $\{h(a) : a < \delta\}$ には $\kappa$ よりも要素が少ないため、たとえば $\beta < \kappa$ によって制限されます。これで、$f(a) \in F(a)$ は $a < \delta$ ごとに $f(a) < \beta$ を与えます。

したがって、$M[G]$ では、順序数 $\delta < \kappa$ から $\kappa$ への関数は最終的ではありません。したがって、$M[G]$ の $\operatorname{cf} \kappa = \kappa$ となります。共同ファイナリティは基数 (@prop:cof-cof-cof) であるため、$\kappa$ は $M[G]$ の通常の基数です。

*ステップ 2: パート 1.* $\lambda \in M$ を極限順序数とし、$\kappa = \operatorname{cf} \lambda$ を $M$ とします。 $M$ には厳密に増加する共終関数 $h: \kappa \to \lambda$ があります。 $M[G]$でもまだそのような機能です。 $M[G]$ における $\lambda$ と $\kappa$ の共終性を @lem:cof-any-map と比較します。 $c: \delta \to \kappa$ が $\kappa$ の共同最終である場合、$h \circ c$ は $\lambda$ の共同最終です。 $c: \delta \to \lambda$ が $\lambda$ で cofinal である場合、$a$ を $h(\xi) \ge c(a)$ と最も小さい $\xi$ に送信するマップは、$\kappa$ で cofinal になります。したがって、$M[G]$ では 2 つの共終性が等しくなります。 $M$ では、$\kappa$ は $\omega$、または通常の不可算基数です。どちらの場合も、$M[G]$ の $\operatorname{cf} \kappa = \kappa$、$\omega$ の場合は各推移モデルで $\omega$ であるため、それ以外の場合はステップ 1 による。

*ステップ 3: パート 2.* $\kappa$ が $M$ の枢機卿ではない場合、$M$ のマップはこれを示し、マップは $M[G]$ にあります。したがって、$M[G]$ の各基数は $M$ の基数になります。逆に、$\kappa$ を $M$ の基数とします。 $\kappa \le \omega$ の場合、それは各推移モデルの基数です。 $\kappa$ が $M$ の不可算後継基数である場合、$M$ (@thm:cof-successor-regular) では正規です。ステップ 1 では、$M[G]$ の基数になります。 $\kappa$ が $M$ の不可算極限基数である場合、それはその下の $M$ の後続基数の上限です。これらは $M[G]$ の枢機卿であり、枢機卿の最高位は枢機卿です。

したがって、$M$ と $M[G]$ の無限基数は、同じ順序の同じ順序数です。無限基数 $\omega_\alpha$ の数 $\alpha$ は、この順序での位置になります。ということで$\omega_\alpha^{M[G]} = \omega_\alpha^M$。
:::

$M$ に ccc を含むポセットの場合、モデルなしで $\omega_1$ および $\omega_2$ を書くことができ、$\aleph_\alpha$ も書くことができます。

::: example ex:cnch-preserved (何が残るか、何が残らないのか)
$\operatorname{Fn}(\omega_2^M \times \omega, 2)$ から $M[G]$ を取得します。順序数 $\omega_1^M$ と $\omega_2^M$ は最初の 2 つの不可算基数であり、$\omega_\omega^M$ は両方のモデルで共終点 $\omega$ を持ちます。ただし、*冪集合のサイズ*は変更される可能性があります。 $M$ には $\mathcal{P}(\omega) \cap M$ と一部の枢機卿との間の全単射があり、$M[G]$ にはまだそれが存在します。ただし、$\mathcal{P}(\omega) \cap M$ は、$\omega$ のすべてのサブセットのセットではなくなりました。
:::

::: pitfall
定理は一方向にのみ当てはまります。 $M$ に ccc がないポセットでも、すべての基数を保持できます。セクション 6.6 では、$\omega_1$ を保存する ccc のないポセットについて説明します。次の章では、枢機卿が残る他の理由を見つけます。
:::

::: check chk:cnch-cardinals
1. このセクションの冒頭の関数 $f$ を $p = \{((2, 0), 0), ((2, 1), 1), ((5, 3), 1)\}$ とします。 @eq:cnch-possible がこの $p$ に与えるセット $F(2)$ と $F(5)$ を見つけます。
2. @lem:cnch-approximation の証明では、$M$ の選択公理をどこで使用しますか?
3. $M$ の $\mathbb{P}$ の各アンチチェーンには最大で $\aleph_1$ 要素があるとします。 $F(a)$のどのサイズが可能ですか?定理のステップ 1 は $\kappa = \omega_1^M$ および $\kappa = \omega_2^M$ に対しても機能しますか?
4. $\mathbb{P}$ に $M$ の ccc を持たせます。 $M[G]$ には、$M$ で可算可能な $M$ のセットのサブセットではない、$M$ の順序数の可算セット $X$ を含めることはできますか?
:::
