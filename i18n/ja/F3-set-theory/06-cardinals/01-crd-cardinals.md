---
title: 最初の序数と基数
---

F1、第 10 章では、サイズに名前を付けずにセットのサイズを比較しています。 2 つのセットは、全単射が結合する場合 (@def:equinumerous) は等数であり、$A$ が $B$ (@def:card-at-most) に注入される場合は $A \preceq B$ になります。このセクションでは、等数の整順序可能な集合の各クラスから 1 つの集合 (順順序数) を選択し、それをクラスの基数と呼びます。

## F1が証明したこと

F1 の 3 つの事実は、その証拠が与えられた地図から地図を構築するため、変更されることなく ZF に引き継がれます。

1. 等数性は帰納的、対称的、推移的です。
2. $A \preceq B$ と $B \preceq A$ の場合、$A$ と $B$ は等数になります。これはシュレーダー・バーンスタインの定理、@thm:schroeder-bernstein です。
3. 冪集合、つまり $A \preceq \mathcal{P}(A)$ と同等のセットはありません。つまり、$A \prec \mathcal{P}(A)$。これがカントールの定理、@thm:cantor-power-setです。

等数の空でない集合の各クラスは適切なクラスであるため、関係 $A \approx B$ は集合上の関係ではありません。サイズに名前を付けるには、各クラスに 1 つのセットが必要です。第 3 章の順序数は、順序が整った各セットに対してそれを示します。

## 初期順序数

それぞれの無限順序数は、多くのより大きな順序数と等価です。 $\omega$ を $0$ に送信し、各 $n < \omega$ を $n + 1$ に送信するマップは、$\omega + 1$ から $\omega$ への全単射です。同様に、$\omega \cdot 2$と$\omega^2$も可算です。より小さい順序数と等価ではない順序数が必要です。

::: definition def:crd-initial-ordinal (最初の序数)
順序数 $\kappa$ は、$\alpha < \kappa$ が $\kappa$ と同数でない場合の **初期順序数** です。
:::

::: lean def:crd-initial-ordinal
:::

F1 の鳩の巣原理により、有限集合はそれ自体の適切な部分集合と同数ではないため、各自然数 $n$ は初期順序数です。各 $n < \omega$ は有限であり、$\omega$ は有限ではないため、順序数 $\omega$ は初期順序数です。上記の全単射によれば、順序数 $\omega + 1$ はそうではありません。

::: proposition prop:crd-initial-limit (無限の初期序数は限界です)
無限の初期順序はそれぞれ極限順序です。
:::

::: proof
$\alpha$ を無限順序数とします。続いて$\omega \subseteq \alpha$。 $f(\alpha) = 0$ を含む $\alpha + 1$ 上のマップ $f$、$n < \omega$ の $f(n) = n + 1$、および $\omega \le \beta < \alpha$ の $f(\beta) = \beta$ は、$\alpha + 1$ から $\alpha$ への全単射です。したがって、後継の $\alpha + 1$ は、より小さい通常の $\alpha$ と同数であり、初期のものではありません。無限順序数は $0$ ではないため、@prop:wo-three-kinds によって無限の初期順序数が制限となります。
:::

::: lean prop:crd-initial-limit
:::

逆は失敗します。$\omega \cdot 2$ は極限順序数であり、可算です。

## セットの枢機卿

::: proposition prop:crd-unique-initial (サイズごとに 1 つの最初の序数)
$A$ を順序の整ったセットとする。したがって、正確に 1 つの初期順序数が $A$ と等価になります。これは、$A$ の最小順序数と同数です。
:::

::: proof
$A$ の適切な順序は、@thm:wo-ordinal-type による順序タイプ $\alpha$ を持ち、同型写像は $A$ から $\alpha$ への全単射です。したがって、$A$ と同数の順序数のクラスは空ではなく、順序数が適切に順序付けされているため、最小要素 $\kappa$ を持ちます。 $\beta < \kappa$ が $\kappa$ と同数である場合、$\kappa$ の選択に反して、$A$ と同数になります。したがって、$\kappa$ は初期順序数です。

$\kappa < \kappa'$ を $A$ と同数の 2 つの初期順序数とします。この場合、$\kappa$ と $\kappa'$ は等数であり、$\kappa'$ は初期値ではありません。したがって、1つだけあります。
:::

::: lean prop:crd-unique-initial
:::

::: definition def:crd-cardinal (枢機卿)
**基数**、または基数は、最初の順序数です。順序が整った集合 $A$ の場合、$|A|$ と書かれた $A$ の基数は、$A$ の最小順序数と等価になります。
:::

::: lean def:crd-cardinal
:::

ZF では選択の余地なく、一部のセットの順序が整っていない可能性があり、その場合、$|A|$ は意味を持ちません。第 7 章では、選択公理が各セットに適切な順序を与えることを証明します。 @sec:crd-exponentiation からは、各セットに基数が含まれるように、選択した公理を使用します。それまでは、カーディナルを獲得する各セットは、名前を付けることができる順序の整ったセットになります。

有限セットの場合、$|A|$ は F1 の要素の数です。$A$ が $n = \{0, 1, \dots, n - 1\}$ と同数の場合、$|A| = n$ となります。基数として、$\omega$ は $\aleph_0$ と書かれ、それぞれの可算無限集合のサイズになります。この章では、$\kappa$、$\lambda$、および $\mu$ は枢機卿を表します。基数が無限の場合、$\kappa$ と $\aleph_\alpha$ は同じセットに $\omega_\alpha$ という名前を付け、文字の選択によってそれをどのように見るかが決まります。

::: proposition prop:crd-compare (カージナルスは大きさを比較する)
$A$ と $B$ を適切な順序で設定するとします。

1. $A$ と $B$ が等しい場合に限り、$|A| = |B|$。
2. $A \preceq B$ の場合に限り、$|A| \le |B|$。
3. このような 2 つのセットの場合、$A \preceq B$ または $B \preceq A$。
:::

::: proof
1. $A \approx B$ の場合、$|A|$ と $|B|$ は $A$ と同数の初期順序数であり、@prop:crd-unique-initial だけ等しくなります。 $|A| = |B|$の場合は$A \approx |A| = |B| \approx B$。

2. $|A| \le |B|$ の場合、$|A| \subseteq |B|$、および $A \approx |A| \subseteq |B| \approx B$ は、$A$ から $B$ への注入を行います。 $A \preceq B$ とし、$|B| < |A|$ とする。次に、$|B| \subseteq |A|$、つまり $|B| \preceq |A|$ です。 $A \preceq B$からの$|A| \preceq |B|$も。 @thm:schroeder-bernstein により、$|A|$ は小さい方の順序数 $|B|$ と等価であり、初期値ではありません。これは誤りなので、$|A| \le |B|$。

3. 任意の 2 つの順序数は、@thm:wo-comparison によって比較されるため、$|A| \le |B|$ または $|B| \le |A|$ となります。パート 2 で証明が終わります。
:::

::: lean prop:crd-compare
:::

パート 3 には順序が必要です。それらがなければ、任意の 2 つのセットの比較は選択公理と同等になります。ハートグスは 1915 年に次のセクションの定理を使ってこれを証明しました。 F1は@rem:card-axiom-of-choiceでそう述べた。

::: pitfall
順序数 $\omega + 1$ と基数 $|\omega + 1|$ は異なるセットです。順序数の $\omega + 1$ は $\omega \cup \{\omega\}$ ですが、$|\omega + 1| = \omega = \aleph_0$ です。順序数は初期値である場合にのみ基数であり、ほとんどの無限順序数はそうではありません。
:::

::: check chk:crd-cardinals
1. $7$、$\omega$、$\omega + 7$、$\omega \cdot 2$、$\omega^\omega$ のうち、基数はどれですか?
2. $|\omega^2 + 3|$ と $|\{0, 2, 4, 6\}|$ を与えます。
3. $\omega \cdot 2$ から $\omega$ への全単射を書き込みます。
:::
