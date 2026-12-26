---
title: コンピューティング
---

この章のフィルターは無限です。しかし、そのツールのうちの 2 つは、プログラムで計算できる自然数に関する関数です。簿記と、ほぼ素な族です。プログラムは`examples/F9/martin`にあります。

## 数値のペアに関する簿記関数

タスク $(\beta, \gamma)$ がステップ $\beta$ に表示され、番号 $\gamma$ が付けられます。 $\kappa = \omega$ の場合、成長する正方形の側面に沿ってタスクを実行できます。番号 $m$ のパスは、$\max(\beta, \gamma) = m$ のすべてのタスクを通過します。 $(0, m)$ から始まり、$(m, m)$ に進み、そこから $(m, 0)$ に進みます。その前に、小さな正方形の $m^2$ タスクが来ます。

::: algorithm alg:itma-bookkeeping (簿記はω×ωで)
入力: ターン $t \in \omega$。出力: タスク $\pi(t) = (\beta, \gamma)$。

1. $m$を$m^2 \le t$の最大数とし、$j = t - m^2$とします。つまり、$0 \le j \le 2m$。
2. $j \le m$の場合は$(j, m)$を出します。
3. $j > m$の場合は$(m, 2m - j)$を出します。
:::

*なぜ正しいのか* 固定 $m$ の場合、値 $j = 0, \dots, m$ は $(0, m), \dots, (m, m)$ を与え、$j = m + 1, \dots, 2m$ は $(m, m - 1), \dots, (m, 0)$ を与えます。したがって、$\max(\beta, \gamma) = m$ の各タスクは 1 回だけ発生し、$\pi$ は $\omega$ から $\omega \times \omega$ への全単射です。 $(\beta, \gamma)$の順番は
$$ t = \begin{cases} \gamma^2 + \beta & \text{if } \beta \le \gamma, \\ \beta^2 + 2 \beta - \gamma & \text{if } \beta > \gamma . \end{cases} $$ {#eq:itma-turn}
どちらの場合も $\beta \le \beta^2 \le t$ または $\beta \le \gamma^2 + \beta = t$。したがって、タスクは表示される前に処理されず、$\pi$ は @lem:itma-bookkeeping の 2 つのプロパティを持ちます。

```go file=examples/F9/martin/martin.go region=task
// Task returns the task (beta, gamma) that is treated at turn t. The number t is at least 0.
func Task(t int) (beta, gamma int) {
    m := root(t)
    j := t - m*m
    if j <= m {
        return j, m
    }
    return m, 2*m - j
}

// Turn returns the turn at which the task (beta, gamma) is treated.
func Turn(beta, gamma int) int {
    if m := gamma; beta <= m {
        return m*m + beta
    }
    m := beta
    return m*m + 2*m - gamma
}
```

::: example ex:itma-turns (最初の25ターン)
最初のターンでは $(0, 0)$、次に $(0, 1), (1, 1), (1, 0)$、次に $(0, 2), (1, 2), (2, 2), (2, 1), (2, 0)$ を扱います。表は各タスクの順番を $\beta, \gamma \le 4$ で示します。

| | $\gamma = 0$ | $1$ | | | |
|---|---:|---:|---:|---:|---:|
| $\beta = 0$ | 0 | 1 | 4 | 9 | 16 |
| $\beta = 1$ | 3 | 2 | 5 | 10 | 17 |
| $\beta = 2$ | 8 | 7 | 6 | 11 | 18 |
| $\beta = 3$ | 15 | 14 | 13 | 12 | 19 |
| $\beta = 4$ | 24 | 23 | 22 | 21 | 20 |

タスク $(4, 0)$ はステップ $4$ に表示され、ターン $24$ で処理されます。 $20$ステップ待ちます。この広場の他のタスクはこれ以上長く待つことはありません。
:::

## 数値の集合としての分岐

@lem:itma-branches では、ほぼ素な集合は可算集合 $2^{<\omega}$ の部分集合です。レベルごとにノードに番号を付けます。ルートは $0$ で、ノード $a$ には後継の $2a + 1$ (エントリ $0$ の場合) および $2a + 2$ (エントリ $1$ の場合) があります。この場合、ブランチは自然数のセットになります。
$$ \begin{aligned} 00000\dots &: \ 0, 1, 3, 7, 15, 31, \dots \\ 11111\dots &: \ 0, 2, 6, 14, 30, 62, \dots \\ 01010\dots &: \ 0, 1, 4, 9, 20, 41, \dots \end{aligned} $$ {#eq:itma-支店番号}
@ex:itma-ones の集合 $X$ は、$0$ を除いた偶数の集合です。

長さ $4$ の $16$ シーケンスがあるため、有限分岐の $120$ ペアになります。最初の違いが $k$ の場所にある場合、ブランチには $k + 1$ の共通ノードがあります。共通の始まりが $2^k$ あり、各休符の両側に $3 - k$ の空き場所があります。それで、あります
$$ 2^k \cdot 2^{3 - k} \cdot 2^{3 - k} = 2^{6 - k} $$
そのようなペア: $k = 0, 1, 2, 3$ の場合は、$64$、$32$、$16$、および $8$。プログラムは同じ数字を数えます。したがって、ほとんどのペアは早期に別れますが、一部のペアは私たちが望む限り一緒にいます。それぞれの交点は有限ですが、ファミリーのすべての交点を制限する数字はありません。

::: check chk:itma-computing
1. ターン $30$ ではどのタスクが処理されますか?タスク $(5, 2)$ はどのターンで処理されますか?
2. 友人は、$(0, d)$ から $(d, 0)$ まで、対角線 $\beta + \gamma = 0, 1, 2, \dots$ に沿った歩道を使用しています。各タスクは出現後に処理されますか?
3. どのブランチに番号 $11$ のノードが含まれていますか?また、ゼロが続くブランチ上の次のノードは何ですか?
:::
