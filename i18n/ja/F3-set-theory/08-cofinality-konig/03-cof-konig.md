---
title: König's theorem
---

第 6 章では、基数族の和と積 (@def:crd-family-sum) を定義しました。ファミリ $(\kappa_i)_{i \in I}$ と $|K_i| = \kappa_i$ の場合、和 $\sum_i \kappa_i$ は素和集合 $\bigcup_i \{i\} \times K_i$ のサイズであり、積 $\prod_i \kappa_i$ は積 $\prod_i K_i$ のサイズです。ケーニッヒの定理は和と積を比較します。

::: theorem thm:cof-konig (König's theorem)
$(\kappa_i)_{i \in I}$ と $(\lambda_i)_{i \in I}$ を、各 $i \in I$ に対して $\kappa_i < \lambda_i$ を持つ枢機卿のファミリーとする。それから
$$\sum_{i \in I} \kappa_i < \prod_{i \in I} \lambda_i.$$
:::

::: proof
$K_i$ および $L_i$ と $|K_i| = \kappa_i$ および $|L_i| = \lambda_i$ をセットにします。 $S = \bigcup_i \{i\} \times K_i$ と $P = \prod_i L_i$ にしましょう。

まず、$F : S \to P$ には関数がありません。 $F : S \to P$にしましょう。各 $i$ のセット $D_i = \{F(i, k)(i) : k \in K_i\} \subseteq L_i$ は $K_i$ のイメージです。したがって、$|D_i| \le \kappa_i < \lambda_i$ および $L_i \setminus D_i$ は空ではありません。選択により、各 $i$ に対して $d(i) \in L_i \setminus D_i$ を選択します。続いて$d \in P$。それぞれ $(i, k) \in S$、$d(i) \ne F(i, k)(i)$、つまり $d \ne F(i, k)$ です。したがって、$d$ は $F$ の範囲内にありません。

次に、$g : P \to S$ がインジェクションであると仮定します。各 $L_i$ は空ではないため、$P$ は選択により空ではありません。次に、$g$ には左逆関数 (@def:left-inverse)、つまり $S$ から $P$ への関数があります。これは最初の部分では誤りです。したがって、$|P| \le |S|$ は false です。選択により、任意の 2 つの基数が比較 (@thm:cho-equivalence) されるため、$|S| < |P|$ になります。
:::

::: lean thm:cof-konig
:::

これは **ケーニッヒの定理** です。証明は対角論法です。カントールの集合は $x$ で $f(x)$ と異なるため、点 $d$ は $i$ の $F(i, k)$ と異なります。 @fig:cof-konig-diagonal は、有限ファミリの引数を示します。

::: figure fig:cof-konig-diagonal {fig=f3-cof-konig-diagonal width=0.6}
$\kappa = (1, 2, 2)$ および $\lambda = (2, 3, 3)$ のケーニッヒの対角線。各行は、和の要素、つまり積のタプルのイメージです。ピース $i$ の行は、列 $i$ の最大 $\kappa_i$ 値を使用します (網掛け付き)。新しいタプル $d$ は、列 $i$ にピース $i$ が使用していない値を取り込むため、$d$ は各行とは異なります。
:::

カントールの定理は特殊な場合です。

::: proposition prop:cof-cantor-special (ケーニッヒのカントールの定理)
各基数 $\kappa$、$\kappa < 2^\kappa$。
:::

::: proof
$I$ をサイズ $\kappa$ のセットとし、それぞれの $i \in I$ を $\kappa_i = 1$ および $\lambda_i = 2$ とします。合計 $\sum_{i \in I} 1$ は $I \times \{0\}$ のサイズ、つまり $\kappa$ です。製品 $\prod_{i \in I} 2$ は、$I$ から $2$ までの機能をまとめたサイズの $2^\kappa$ (@def:crd-power) です。ケーニッヒの定理により $\kappa < 2^\kappa$ が得られます。
:::

::: lean prop:cof-cantor-special
:::

この証明は選択を使用しますが、F1 のカントールの証明は選択を使用しません (@cor:card-power-larger)。仮説 $\kappa_i < \lambda_i$ を $\kappa_i \le \lambda_i$ に弱めることはできません。 $\kappa = \lambda = (2, 2)$ の場合、和と積は両方とも $4$ になります。 $\kappa_n = \lambda_n = 1$ と $n < \omega$ の場合、合計は $\aleph_0$、積は $1$ になります。

## 有限家族

自然数の有限族の場合、ケーニッヒの定理の証明は計算です。各 $L_i$ は最小要素を持つ数値のセットであるため、選択の必要はありません。

::: algorithm alg:cof-konig-finite (有限家族の対角点)
入力: $i < n$ の自然数 $\kappa_i < \lambda_i$、および和から積へのマップ $F$: $j < \kappa_i$ の場合、$F(i, j)$ は、エントリ $k$ が $\lambda_k$ より下にあるタプルです。出力: $F$ の範囲外の積のタプル $d$。

各 $i < n$ について、$j < \kappa_i$ の値 $F(i, j)(i)$ をマークし、$d(i)$ をマークされていない $\lambda_i$ 未満の最小値とします。
:::

最大で $\kappa_i$ の値がマークされるため、$d(i) \le \kappa_i < \lambda_i$ になります。

```go file=examples/F3/cof/cof.go region=konig
// Diagonal takes sizes kappa[i] < lambda[i] and a map f from the disjoint sum of the kappa[i] to the product of
// the lambda[i]: for j < kappa[i], f(i, j) is a tuple whose entry k is below lambda[k]. It returns a tuple of the
// product that f misses: entry i avoids entry i of each of the kappa[i] tuples f(i, j).
func Diagonal(kappa, lambda []int, f func(i, j int) []int) []int {
    d := make([]int, len(kappa))
    for i := range kappa {
        used := make([]bool, lambda[i])
        for j := 0; j < kappa[i]; j++ {
            used[f(i, j)[i]] = true
        }
        v := 0
        for used[v] { // stops below lambda[i], since at most kappa[i] values are used
            v++
        }
        d[i] = v
    }
    return d
}
```

テストでは、4 つの小さなファミリーの各マップでアルゴリズムを実行します。 $\kappa = (1, 2)$ と $\lambda = (2, 3)$ の場合、和には $3$ 要素があり、積には $6$ があるため、$6^3 = 216$ マップが存在します。いずれの場合も、タプル $d$ はマップの範囲外にあります。このテストでは、2000 のランダムな家族と地図もチェックされます。

::: check chk:cof-konig
1. $\kappa = (1, 1)$ と $\lambda = (2, 2)$ を、$F(0, 0) = (0, 1)$ と $F(1, 0) = (0, 0)$ とします。 @alg:cof-konig-finite のタプル $d$ を見つけます。
2. $\kappa = (1, 2, 3)$ と $\lambda = (2, 3, 4)$ の和と積を求めます。
3. @thm:cof-konig の証明で選択が使用される 3 つの場所に名前を付けます。
:::
