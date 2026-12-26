---
title: 二項定理
---

Expand the powers of $a + b$ and look at the numbers in front of the terms:
$$ \begin{aligned} (a + b)^1 &= a + b, \\ (a + b)^2 &= a^2 + 2ab + b^2, \\ (a + b)^3 &= a^3 + 3a^2 b + 3ab^2 + b^3, \\ (a + b)^4 &= a^4 + 4a^3 b + 6a^2 b^2 + 4ab^3 + b^4 . \end{aligned} $$
番号は、$1, 1$、$1, 2, 1$、$1, 3, 3, 1$、$1, 4, 6, 4, 1$ です。それぞれの内側の数値は、その上の 2 つの数値 ($3 = 1 + 2$ および $6 = 3 + 3$) の合計です。 To see why, multiply $(a + b)^3$ by $a + b$.結果の用語 $a^2 b^2$ は、$a \cdot 3ab^2$ と $b \cdot 3a^2 b$ から来ているため、その番号は $3 + 3$ です。このセクションでは、パターンを帰納的定義に変換し、帰納法によって $(a + b)^n$ の公式を証明します。

## パスカルの法則

::: definition def:binomial-coefficient
**二項係数** $\binom{n}{k}$ ($n, k \in \mathbb{N}$ の場合) は、$n$ の再帰によって定義されます。
$$ \binom{n}{0} = 1, \qquad \binom{0}{k + 1} = 0, \qquad \binom{n + 1}{k + 1} = \binom{n}{k} + \binom{n}{k + 1} . $$
We read $\binom{n}{k}$ as "$n$ choose $k$". The third equation is Pascal's rule.
:::

行に書かれた二項係数は **パスカルの三角形**、@fig:pascal-triangle: 行 $n$ リスト $\binom{n}{0}, \binom{n}{1}, \dots, \binom{n}{n}$ を作成し、各内側のエントリはその上の 2 つのエントリの合計です。

::: figure fig:pascal-triangle {fig=f1-pascal-triangle width=0.64}
パスカルの三角形、行 0 ～ 7。各エントリは、その上の 2 つのエントリの合計です。 the marked entries show $\binom{4}{1} + \binom{4}{2} = 4 + 6 = 10 = \binom{5}{2}$.
:::

三角形は、その先の値が 0 であるため、エッジで停止します。定義ではすべての $k$ の値が与えられているため、これには証明が必要です。

::: lemma lem:ind-choose-edge (The edges of the triangle)
各 $n \in \mathbb{N}$: $k > n$ ごとの $\binom{n}{k} = 0$、および $\binom{n}{n} = 1$。
:::

::: proof
$n$ の誘導により。定義により、$n = 0$ の場合は $\binom{0}{0} = 1$、$k \geq 1$ の場合は $\binom{0}{k} = 0$。 $n$ のクレームを想定します。 $k > n + 1$の場合は、$k = j + 1$を$j > n$と書きます。次に、$j > n$と$j + 1 > n$なので、$\binom{n+1}{j+1} = \binom{n}{j} + \binom{n}{j+1} = 0 + 0 = 0$です。そして$\binom{n+1}{n+1} = \binom{n}{n} + \binom{n}{n+1} = 1 + 0 = 1$。
:::

::: lean lem:ind-choose-edge
:::

## 同じ数字の他の 2 つの面

::: proposition prop:ind-choose-factorial (階乗式)
$0 \leq k \leq n$の場合、
$$ \binom{n}{k} = \frac{n!}{k! \, (n - k)!} . $$
:::

たとえば、三角形の場合のように、$\binom{5}{2} = 120 / (2 \cdot 6) = 10$。

::: proof
$n$ の帰納法により、「式は $0 \leq k \leq n$ の各 $k$ に当てはまります」というステートメントを使用します。 $n = 0$ の場合、唯一のケースは $k = 0$ であり、両側が 1 になります。

$n$ のステートメントを仮定し、$0 \leq k \leq n + 1$ とします。 $k = 0$ の場合は両側が 1 になります。$k = n + 1$ の場合は、@lem:ind-choose-edge により両側が 1 になります。 $1 \leq k \leq n$ の場合、$k - 1$ と $k$ は両方とも 0 から $n$ の間にあるため、パスカルの規則と帰納法仮説により次のようになります。
$$ \binom{n+1}{k} = \frac{n!}{(k-1)! \, (n-k+1)!} + \frac{n!}{k! \, (n-k)!} = \frac{n! \, k + n! \, (n + 1 - k)}{k! \, (n + 1 - k)!} = \frac{(n + 1)!}{k! \, (n + 1 - k)!} . $$
中間のステップでは、$k! = k \cdot (k - 1)!$ と $(n + 1 - k)! = (n + 1 - k) \cdot (n - k)!$ を使用して、分母 $k! \, (n + 1 - k)!$ に両方の分数を書き込みます。
:::

この式は 1 つの係数を計算するのに適しており、$\binom{n}{k} = \binom{n}{n - k}$ の対称性が一目でわかります。再帰は行全体の計算や帰納法による証明に適しています。

::: proposition prop:ind-choose-subsets (サブセットのカウント)
$n, k \in \mathbb{N}$ の場合、セット $\{1, 2, \dots, n\}$ には、$k$ 要素を含む $\binom{n}{k}$ サブセットがあります。
:::

たとえば、2 つの要素を持つ $\{1, 2, 3, 4\}$ のサブセットは、$\{1, 2\}$、$\{1, 3\}$、$\{1, 4\}$、$\{2, 3\}$、$\{2, 4\}$、$\{3, 4\}$、および $\binom{4}{2} = 6$ です。これが、「$n$ が $k$ を選択する」という読み方の理由です。$\binom{n}{k}$ は、$n$ から $k$ のものを選択する方法を数えます。

::: proof
$s(n, k)$ を、$k$ 要素を持つ $\{1, \dots, n\}$ のサブセットの数とします。 $s$ が @def:binomial-coefficient の 3 つの方程式に従うことを示します。次に、@prop:recursion-unique のように、$n$ の帰納法によって $s(n, k) = \binom{n}{k}$ になります。

各セットには要素が 0 のサブセットが 1 つあり、空のセット、つまり $s(n, 0) = 1$ になります。空のセットには $k + 1$ 要素を含むサブセットがないため、$s(0, k + 1) = 0$ になります。 3 番目の方程式では、$k + 1$ 要素を含む $\{1, \dots, n + 1\}$ のサブセットを 2 種類に分割します。 $n + 1$ のないものは、$k + 1$ 要素を持つ $\{1, \dots, n\}$ のサブセットであり、そのうちの $s(n, k + 1)$ があります。 $n + 1$ を持つものは $A \cup \{n + 1\}$ で、$A$ は $k$ 要素を持つ $\{1, \dots, n\}$ のサブセットであり、そのうちの $s(n, k)$ があります。ということで$s(n + 1, k + 1) = s(n, k) + s(n, k + 1)$。
:::

この証明では、数えることからわかるように、有限集合のサイズを使用します。第 10 章では「要素の数」を正確にし、D1 離散数学ではそれを計算する技術を構築します。

## 二項定理

::: theorem thm:binomial-theorem (二項定理)
$a$ と $b$ を実数とする。各 $n \in \mathbb{N}$ について、
$$ (a + b)^n = \sum_{k=0}^{n} \binom{n}{k} a^k b^{n-k} . $$
:::

$n = 4$ の場合、合計は $b^4 + 4ab^3 + 6a^2b^2 + 4a^3b + a^4$ で、これはセクションの先頭の展開です。

::: proof
$n$ の誘導により。 $n = 0$ の場合は両側が 1 になります。

$n$ の式を仮定します。 $a + b$ を掛けます。
$$ (a + b)^{n+1} = \sum_{k=0}^{n} \binom{n}{k} a^{k+1} b^{n-k} + \sum_{k=0}^{n} \binom{n}{k} a^k b^{n+1-k} . $$
最初の合計には、$j = k + 1$ と書き込みます。 $\sum_{j=1}^{n+1} \binom{n}{j-1} a^j b^{n+1-j}$となります。 2 番目の合計では、$k$ に対して $j$ を書き込みます。 $\sum_{j=0}^{n} \binom{n}{j} a^j b^{n+1-j}$です。次に、同じパワー $a^j b^{n+1-j}$ の用語を収集します。

- $j = 0$ の場合、2 番目の合計にのみ $\binom{n}{0} b^{n+1} = \binom{n+1}{0} b^{n+1}$ という項があります。
- $j = n + 1$ の場合、最初の合計にのみ、@lem:ind-choose-edge による項 $\binom{n}{n} a^{n+1} = \binom{n+1}{n+1} a^{n+1}$ があります。
- $1 \leq j \leq n$ の場合、両方の合計に項があり、パスカルの法則により、前にある数字は $\binom{n}{j-1} + \binom{n}{j} = \binom{n+1}{j}$ になります。

したがって、$(a + b)^{n+1} = \sum_{j=0}^{n+1} \binom{n+1}{j} a^j b^{n+1-j}$、これは $n + 1$ の式です。
:::

::: corollary cor:ind-row-sums (行の合計)
各 $n \in \mathbb{N}$、$\sum_{k=0}^{n} \binom{n}{k} = 2^n$、および各 $n \geq 1$、$\sum_{k=0}^{n} (-1)^k \binom{n}{k} = 0$。
:::

::: proof
最初の合計には @thm:binomial-theorem に $a = b = 1$ を、2 番目には $a = -1$、$b = 1$ を入れます。 $n \geq 1$の場合、左側は$0^n = 0$です。
:::

最初の合計もカウントされます。@prop:ind-choose-subsets によって、これは $\{1, \dots, n\}$ のすべてのサブセットの数になるため、$n$ 要素を含むセットには $2^n$ サブセットがあります。これは第 4 章の @prop:sets-power-set-size で、帰納法による証明が行われています。 2 番目の合計は、少なくとも 1 つの要素を含むセットには、奇数サイズのサブセットと同じ数の偶数サイズのサブセットがあることを示します。行4: $1 + 6 + 1 = 4 + 4$を確認してください。

## 三角形の計算

プログラムは、定義どおりに、前の行から各行を計算して三角形の行を計算します。 2 つの最後のエントリは 1 で、内側の各エントリはパスカルの規則に基づいています。

```go file=examples/F1/recursion/recursion.go region=pascal
row := []uint64{1} // row 0
for m := 1; m <= n; m++ {
    next := make([]uint64, m+1)
    next[0], next[m] = 1, 1 // C(m, 0) = C(m, m) = 1
    for k := 1; k < m; k++ {
        next[k] = row[k-1] + row[k] // Pascal's rule
    }
    row = next
}
return row
```

このプログラムは加算のみを実行し、@prop:ind-choose-factorial の大きな階乗を形成することはありません。 64 ビット ワードの場合、行 67 までの行が収まります。

::: pitfall pit:ind-freshman-power
二項定理は、$2ab = 0$ がない限り $(a + b)^2 = a^2 + b^2$ が偽であること、および $n \geq 2$ については一般に $(a + b)^n = a^n + b^n$ が偽であることを示しています。つまり、$0 < k < n$ を伴う内項 $\binom{n}{k} a^k b^{n-k}$ が欠落しています。たとえば、$(1 + 1)^3 = 8$ ではなく、$1^3 + 1^3 = 2$ です。同じ間違いが $\sqrt{a + b} = \sqrt{a} + \sqrt{b}$ にも表示されますが、$a = b = 1$ では失敗します。和のべき乗を確認したら、二項定理を使用して展開します。
:::

::: check chk:ind-binomial
1. @fig:pascal-triangle の 7 行目からパスカルの三角形の 8 行目を書き込みます。
2. 階乗式で $\binom{10}{3}$ を計算し、@lem:ind-choose-edge で $\binom{7}{9}$ を計算します。
3. $(x + 2)^4$を展開します。
4. 6 つの要素からなるセットには、3 つの要素からなるサブセットがいくつありますか?サブセットは全部でいくつありますか?
:::
