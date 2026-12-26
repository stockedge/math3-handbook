---
title: オメガの帰納と再帰
---

F1 は $\mathbb{N}$ に関する公理として帰納法を採用しました。 ZF では、これは $\omega$ に関する定理であり、その証明は 1 行です: $\omega$ は最小帰納集合です。帰納法から、$\omega$ と $\emptyset$ および $S$ はペアノ システムであることがわかり、F1 の再帰定理が $\omega$ に対して成り立ちます。

## 誘導

::: theorem thm:zrel-omega-induction (オメガの誘導)
$A \subseteq \omega$ にしましょう。 $0 \in A$、および各 $n \in A$ の $S(n) \in A$ の場合は、$A = \omega$。
:::

::: proof
仮説によれば、$A$ は帰納的です。各帰納集合には $\omega$ が含まれるため、$\omega \subseteq A$ になります。 $A \subseteq \omega$ を使用すると、$A = \omega$ になります。
:::

::: lean thm:zrel-omega-induction
:::

実際には、すべての $n \in \omega$ に対してプロパティ $\varphi(n)$ を証明します。分離すると集合 $A = \{n \in \omega : \varphi(n)\}$ が得られ、定理は $A$ に適用されます。したがって、F1 の帰納法は、集合論の公式で述べられる各プロパティに対して当てはまります。 @prop:zrel-nat-transitive の証明では、この形式を 2 回使用しました。

::: example ex:zrel-zero-or-successor (0 以外の各ナチュラルはサクセサです)
$A$ を、$n \in \omega$ と $n = 0$ または $m \in \omega$ の $n = S(m)$ のセットとする。次に、$n \in \omega$ ごとに $0 \in A$、$S(n) \in A$、特に $n \in A$ ごとに。 @thm:zrel-omega-induction、$A = \omega$ による。
:::

## ペアノシステム

::: theorem thm:zrel-omega-peano (オメガはペアノシステムです)
$s = \{(n, S(n)) : n \in \omega\}$ にしましょう。 $s$ は $\omega$ から $\omega$ への関数であり、$(\omega, 0, s)$ はペアノ システムです。
:::

::: proof
セットの$s$は、$n \in \omega$ごとに$S(n) \in \omega$となるため、$\omega \times \omega$から分離して切り出します。各 $n$ には後続関数が 1 つだけあるため、$s$ は $\omega$ から $\omega$ までの関数になります。 @def:peano-system の 3 つの公理を確認します。

1. $s$ は単射です。 $S(m) = S(n)$ を $m, n \in \omega$ にしましょう。 $m \in S(m) = n \cup \{n\}$ なので、$m \in n$ または $m = n$ になります。同様に$n \in m$または$n = m$。 $m \ne n$の場合は、$m \in n$と$n \in m$。 $m$ は推移的 (@prop:zrel-nat-transitive) であるため、$m \in n \in m$ は $m \in m$ を与えますが、@thm:zfc-no-self-member はこれを禁止します。ということで$m = n$。
2. $0$ は $s$: $n \in S(n)$ の値ではないため、$S(n) \ne \emptyset$ になります。
3. 帰納公理は @thm:zrel-omega-induction です。
:::

::: lean thm:zrel-omega-peano
:::

単射の証明には、@thm:zfc-no-self-member による基礎の公理が使用されました。基礎がなくても、帰納法 (@exr:zrel-no-self-member-nat) によって、各 $n \in \omega$ に対する $n \notin n$ を証明できます。したがって、根拠のない ZF も定理を証明します。

## 再帰

F1 の再帰定理は、関数は 0 の値と次の値の規則によって固定されると述べています。 ZFでは次のようになります。

::: theorem thm:zrel-recursion (ZF の再帰定理)
$X$ をセット、$a \in X$ と $g \colon X \to X$ とします。この場合、関数 $f \colon \omega \to X$ は 1 つだけあります。
$$ f(0) = a \quad \text{and} \quad f(S(n)) = g(f(n)) \text{ for each } n \in \omega . $$
:::

::: proof
@thm:zrel-omega-peano により、$(\omega, 0, s)$ はペアノ システムであるため、F1 の @thm:recursion-theorem はまさにそのような $f$ を 1 つ提供します。その証明はZFの証明です。その証明の閉集合は $\omega \times X$ の部分集合であるため、集合 $\mathcal{P}(\omega \times X)$ の要素になります。 $\mathcal{P}(\omega \times X)$から閉集合の集合を分離により切り出し、その積集合を@prop:zfc-intersection-setにより集合とする。他の各ステップは論理のステップ、またはペアノ公理の使用です。
:::

::: lean thm:zrel-recursion
:::

F1 の証明では、2 つのルールに従う最小のペアのセットとして、上から $f$ を構築します。 2 番目の証明では、有限部分の結合として $f$ を下から構築します。一部の $k \in \omega$ のドメインが $S(k)$ である場合、$h(0) = a$ の場合、および各 $i \in k$ の $h(S(i)) = g(h(i))$ の場合、関数 $h$ を *近似* と呼びます。したがって、近似値は $\{0, 1, \dots, k\}$ 上の $f$ の部分です。 @fig:zrel-recursion-approx は、$a = 1$ および $g(x) = 2x$ の近似値を示します。

::: figure fig:zrel-recursion-approx {fig=f3-zrel-recursion-approx width=0.85}
$f(0) = 1$ および $f(S(n)) = 2 f(n)$ を使用した関数 $f$ の近似。近似 $f_k$ は、$(i, 2^i)$ と $i \le k$ のペアのセットです。各行は次の行のサブセットであり、それらすべての和集合である最後の行は $f$ です。
:::

2 番目の証明には 3 つのステップがあり、@exr:zrel-recursion-proof はそれらを書き出すように求めます。

1. 各 $k \in \omega$ には、ドメイン $S(k)$ を持つ近似 $f_k$ が 1 つだけ存在します。 $k$: $f_0 = \{(0, a)\}$、$f_{S(k)} = f_k \cup \{(S(k), g(f_k(k)))\}$ の帰納法で証明してください。
2. 2 つの近似は両方が定義されている場合に一致するため、$j \in k$ は $f_j \subseteq f_k$ になります。
3. 近似は $\mathcal{P}(\omega \times X)$ の要素なので、分離すると集合 $H$ を形成します。共用体 $f = \bigcup H$ はドメイン $\omega$ を持つ関数であり、2 つの規則を満たします。

2 番目の証明は一般化したものです。第 4 章では、ドメインは $\omega$ ではなく順序数です。そこでは、限界にあるステップには以前の単一の値はなく、ピースを結合することが前進する唯一の方法です。

## クラス関数を使用した再帰

場合によっては、セット $X$ にすべての値が事前に含まれていないことがあります。セクション 1.5 のタワーには $F(0) = \omega$ と $F(S(n)) = \mathcal{P}(F(n))$ があり、ルール $x \mapsto \mathcal{P}(x)$ はすべてのセットのクラス関数です。 2 番目の証明は、1 つの変更を加えただけで引き続き機能します。ドメインが有限であるため、各近似はセットであり、「$h$ はドメイン $S(k)$ の近似である」という式は、各 $k$ に対して 1 つの $h$ を正確に定義します。置換すると、これらの近似の集合 $H$ が得られ、$\bigcup H$ が関数 $F$ になります。したがって、@thm:zrel-recursion は、セット $X$ の代わりに置き換えたクラス関数 $g$ に当てはまります。これはセクション 1.5 で約束した公式です。

::: check chk:zrel-recursion
1. $0$以外の各$n \in \omega$について$0 \in n$であることを帰納法で証明してください。
2. $f(0) = 0$ と $f(S(n)) = S(S(f(n)))$ とします。近似 $f_0$、$f_1$、$f_2$ をペアのセットとして記述します。
3. @thm:zrel-omega-peano の証明は、$m$ が推移的であることをどこで示していますか?
:::
