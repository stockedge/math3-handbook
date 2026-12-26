---
title: 「アッカーマン・ペーター関数」
---

加算は後続を反復し、乗算は加算を反復し、累乗は乗算を反復します。はしごを上る各ステップは、新しいプリミティブ再帰です。はしごの段を引数として受け取る関数は、すべての段を一度に登ります。これは、もはや原始的な帰納的ではありません。これが@fig:prec-openingの機能です。

::: definition def:prec-ackermann (アッカーマン・ペーター関数)
**アッカーマン-ピーター関数** $A \colon \mathbb{N}^2 \to \mathbb{N}$ は次のように与えられます。
$$ A(0, n) = n + 1, \qquad A(m + 1, 0) = A(m, 1), \qquad A(m + 1, n + 1) = A(m, A(m + 1, n)). $$ {#eq:prec-ackermann}
:::

::: lean def:prec-ackermann
:::

方程式は関数を定義します。ペアを辞書順に並べます: $m' < m$ の場合は $(m', n') < (m, n)$、または $m' = m$ と $n' < n$。各方程式は、より小さいペアの値から $A(m, n)$ を求めます。$(m, 1)$ と $(m, A(m + 1, n))$ は $(m + 1, \cdot)$ を下回り、$(m + 1, n)$ は $(m + 1, n + 1)$ を下回ります。 $\mathbb{N}^2$ の辞書編集順序には無限の降順連鎖がないため、これに沿った帰納法により、@eq:prec-ackermann を満たす関数が 1 つだけ存在することが証明されます。再帰は *ネスト* されています。外側の呼び出しの 2 番目の引数は関数の値です。

## 行

$m$ を修正し、$n \mapsto A(m, n)$ 行に $A_m$ を書き込みます。最後の 2 つの式により、
$$ A(m + 1, n) = A_m^{(n + 1)}(1), $$ {#eq:prec-ackermann-iterate}
行 $A_m$ は、$n$ の帰納法により、$n + 1$ 回を $1$ に適用しました。したがって、各行はその前の行を繰り返します。 $A_0(n) = n + 1$ から $A(1, n) = 1 + (n + 1) = n + 2$ が得られます。次に、$A(2, n)$ は、$2$ に $n + 1$ 回を加えた $1$ なので、$A(2, n) = 2n + 3$ になります。同様に、$A(3, n) = 2^{n + 3} - 3$、$A(4, n)$は、$n + 3$から2つ引いた$3$(@exr:prec-row-three、@exr:prec-ackermann-rows)の塔となります。 @fig:prec-growth は、$\log_2$ のスケールで行を描画します。

::: figure fig:prec-growth {fig=f5-prec-growth width=1.0}
$\log_2 A(m, n)$ スケールの $m = 0, 1, 2, 3$ および $n \le 12$ の行 $n \mapsto A(m, n)$。最初の 3 行は、各ステップで最大 $2$ ずつ増加し、$2^5$ 未満にとどまります。 $m = 3$、$2^{n + 3} - 3$ の行は直線に近いです。行 $m = 4$ には中空点 $A(4, 0) = 13$ および $A(4, 1) = 65\,533$ があります。矢印は、ページから遠く離れた次の値 $2^{65\,536} - 3$ を指しています。
:::

## スタックを備えたプログラム

方程式 @eq:prec-ackermann は、Go 関数 `Ack` と同様に、再帰関数によって実行できます。再帰が何を保存するかを確認するには、それを明示的な数値のスタックに置き換えます。スタックの最上位にある $m, n$ のペアは、まだ計算されていない値 $A(m, n)$ を表します。

::: algorithm alg:prec-ackermann (スタックによるアッカーマン・ピーター)
入力: $m, n \in \mathbb{N}$。出力: $A(m, n)$。

1. スタックを $m, n$ とし、先頭に $n$ を置きます。
2. スタックには少なくとも 2 つの数値が保持されます。上の 2 つをポップし、$m'$ を $n'$ の下に置きます。
- $m' = 0$ の場合は、$n' + 1$ を押します。
- $m' > 0$ と $n' = 0$ の場合は、$m' - 1$ を押してから $1$ を押します。
- $m' > 0$ と $n' > 0$ の場合は、$m' - 1$、次に $m'$、次に $n' - 1$ を押します
3. スタックに残っている 1 つの数値を返します
:::

3 つのケースは 3 つの方程式です。最後のものは、$m' - 1$ をプッシュして、その上のペア $m', n' - 1$ が計算する $A(m', n' - 1)$ の値を待機します。パッケージの関数 `AckStack` がこれを実行します。

```go file=examples/F5/prec/ackermann.go region=stack
// AckStack computes A(m, n) with an explicit stack (alg:prec-ackermann).
// The stack starts as m, n. Each step pops the top two numbers m', n' and
// pushes n' + 1 when m' = 0, the pair m' - 1, 1 when n' = 0, and the triple
// m' - 1, m', n' - 1 otherwise. The run ends when one number is left. If
// show is not nil, it is called with the stack before each step and at the end.
func AckStack(m, n int, show func([]int)) (value, steps, height int) {
    s := []int{m, n}
    for len(s) > 1 {
        if show != nil {
            show(s)
        }
        height = max(height, len(s))
        a, b := s[len(s)-2], s[len(s)-1]
        s = s[:len(s)-2]
        switch {
        case a == 0:
            s = append(s, b+1)
        case b == 0:
            s = append(s, a-1, 1)
        default:
            s = append(s, a-1, a, b-1)
        }
        steps++
    }
    if show != nil {
        show(s)
    }
    return s[0], steps, height
}
```

@fig:prec-ackermann-stack は、$2, 1$ での実行を示します。 $14$ ステップが必要で、スタックは $5$ 数まで増加します。

::: figure fig:prec-ackermann-stack {fig=f5-prec-ackermann-stack width=1.0}
入力 $2, 1$ 上の @alg:prec-ackermann のスタック。各ステップ $t = 0, \dots, 14$ に 1 つの列があり、スタックの底部が一番下にあり、次のステップでポップされる 2 つの数字が色付けされています。最初のステップでは、$1, 2, 0$ と $1, 1, 1$ が与えられます。スタックは、ステップ $9$ および $10$ で最高の $5$ 番号を持ち、ステップ $14$ では $A(2, 1) = 5$ のみを保持します。
:::

::: proposition prop:prec-ackermann-computable (アッカーマン・ピーター関数は計算可能です)
1. 数値のすべてのリスト $s$ とすべての $m, n$ について、スタック $s, m, n$ からの @alg:prec-ackermann の実行は、途中で $s$ を変更することなく、スタック $s, A(m, n)$ に到達します。特に、入力 $m, n$ では、$A(m, n)$ で停止します。
2. $A$ は合計計算可能な関数です。
:::

::: proof
1. 辞書順の $(m, n)$ の帰納法により。 $m = 0$の場合、1ステップで$s, n + 1$になります。 $m > 0$ および $n = 0$ の場合、1 ステップで $s, m - 1, 1$ が得られ、$(m - 1, 1) < (m, 0)$ から帰納法により、実行は $s, A(m - 1, 1) = s, A(m, 0)$ に達します。 $m, n > 0$の場合、1ステップで$s, m - 1, m, n - 1$になります。 $(m, n - 1)$ とその下にあるリスト $s, m - 1$ のペアの帰納により、実行は $s, m - 1, A(m, n - 1)$ に達します。 $(m, n)$ 以下の $(m - 1, A(m, n - 1))$ を帰納すると、$s, A(m - 1, A(m, n - 1)) = s, A(m, n)$ に達します。実行は $s$ より上にプッシュした数値のみをポップするため、いかなる場合も $s$ には触れません。
2. $A$ は、その定義により合計です。レジスタ プログラムは、$a_k$ を先頭とするスタック $a_1, \dots, a_k$ を、先頭から @prop:prec-coding の番号 $\operatorname{code}(a_k, \dots, a_1)$ として 1 つのレジスタに保持できます。次に、ポップは $\operatorname{hd}$ と $\operatorname{tl}$、プッシュは $a$ は $z \mapsto \operatorname{cons}(a, z)$、2 つの数値のテストは $\operatorname{lh}(z) \ge 2$ です。これらは、@prop:prec-coding および @thm:prec-computable によって計算できます。つまり、@alg:prec-ackermann はループを備えたマクロ プログラムであり、@prop:rgm-macro はそれをレジスタ プログラムに変換します。パート 1 では、$A$ を計算します。
:::

::: lean prop:prec-ackermann-computable
:::

このプログラムのループのパス数は事前には分からず、$A$ と増加します。ステップはスタック上の最大の数値を最大で $1$ 上げるため、実行には少なくとも $A(m, n) - \max(m, n)$ ステップ (@exr:prec-compute) かかります。 $N(m, n)$をステップ数とします。パート 1 の証明により、
$$ N(0, n) = 1, \qquad N(m + 1, 0) = 1 + N(m, 1), \qquad N(m + 1, n + 1) = 1 + N(m + 1, n) + N(m, A(m + 1, n)). $$
したがって、$N(1, n) = 2n + 2$、そして行 $m = 2$ と $m = 3$ が始まります

| $n$ | $0$ | | | | $4$ | $5$ |
|---|---|---|---|---|---|---|
| $N(2, n)$ | $5$ | | | | $65$ | $90$ |
| $N(3, n)$ | $15$ | | | | $10\,307$ | $42\,438$ |

これらの実行では、最上位のスタックには $A(m, n)$ 番号が保持されます (たとえば、$A(2, 1)$ の場合は $5$、$A(3, 5)$ の場合は $253$)。 $A(4, 1) = 65\,533$ の実行には $2\,862\,984\,010$ ステップがかかります。関数 `AckSteps` は再帰によって $N$ を計算し、テスト `TestAckermann` はそれを `AckStack` と照合します。

## 成長

$A$ が原始帰納的ではないことの証明は、成長を比較します。それにはいくつかの不等式が必要であり、それぞれは短い帰納法です。

::: proposition prop:prec-ackermann-monotone (単調性)
すべての $m, n$:

1. $A(m, n) > n$;
2. $A(m, n + 1) > A(m, n)$;
3. $A(m + 1, n) \ge A(m, n + 1)$;
4. $A(m + 1, n) > A(m, n)$、および$A(m, 0) \ge m + 1$。
5. すべての $m_1, m_2$、$K = \max(m_1, m_2)$、$A(m_1, A(m_2, n)) < A(K + 2, n)$ に対応。

パート 2 と 4 では、$m \le m'$ および $n \le n'$ の場合は常に $A(m, n) \le A(m', n')$ になります。
:::

::: proof
1. $m$ では誘導により、$n$ では各 $m$ に対して。 $A(0, n) = n + 1 > n$。 $A(m + 1, 0) = A(m, 1) > 1 > 0$。 $A(m + 1, n + 1) = A(m, A(m + 1, n)) > A(m + 1, n) > n$、つまり$A(m + 1, n + 1) \ge n + 2$。
2. $A(0, n + 1) = n + 2 > n + 1$。パート1による$A(m + 1, n + 1) = A(m, A(m + 1, n)) > A(m + 1, n)$。
3. $n$ の誘導により。 $n = 0$の場合は両側が$A(m, 1)$となります。 $n + 1$ の場合: 誘導により $A(m + 1, n) \ge A(m, n + 1) > n + 1$、したがって $A(m + 1, n) \ge n + 2$。続いてパート2の$A(m + 1, n + 1) = A(m, A(m + 1, n)) \ge A(m, n + 2)$。
4. $A(m + 1, n) \ge A(m, n + 1) > A(m, n)$、パート 3 と 2 による。したがって、$A(m, 0)$ は、$A(0, 0) = 1$ からの $m$、および $A(m, 0) \ge m + 1$ とともに厳密に増加します。
5. 発言後の発言により、$A(m_1, A(m_2, n)) \le A(K, A(K, n))$。パート 4 では $A(K, n) < A(K + 1, n)$、パート 2 では $A(K, A(K, n)) < A(K, A(K + 1, n)) = A(K + 1, n + 1)$ となります。パート 3、$A(K + 1, n + 1) \le A(K + 2, n)$ による。
:::

::: lean prop:prec-ackermann-monotone
:::

::: theorem thm:prec-ackermann-dominates (Ackermann-Péter dominates) {lean="none: Mathlib has the bound by the Ackermann-Péter function only for functions of one argument"}
すべての基本再帰関数 $f \colon \mathbb{N}^k \to \mathbb{N}$ に対して、すべての $x \in \mathbb{N}^k$ に対して $f(x) < A(m, \max x)$ となるような数値 $m$ があります。
:::

::: proof
用語の帰納法によって。すべての $x$ に対して $f(x) < A(m, \max x)$ を使用する場合、$m$ を $f$ の *bound* として呼び出します。 $m$ が境界である場合、@prop:prec-ackermann-monotone のパート 4 により、すべての $m' \ge m$ も境界になります。以下の部分はその命題を参照しており、$A(1, n) = n + 2$ と $A(2, n) = 2n + 3$ の行は @eq:prec-ackermann-iterate の行です。

*初期機能* $\operatorname{zero}(x) = 0 < A(0, x)$、$\operatorname{succ}(x) = x + 1 < x + 2 = A(1, x)$、$\operatorname{proj}^k_i(x) = x_i \le \max x < A(0, \max x)$。

*構成。* $h = g \circ (f_1, \dots, f_l)$ と $K$ をそれぞれの $g, f_1, \dots, f_l$ の少なくとも境界とする。 $y = (f_1(x), \dots, f_l(x))$にしましょう。それから $\max y < A(K, \max x)$、つまりパート 2 までに、
$$ h(x) = g(y) < A(K, \max y) < A(K, A(K, \max x)) < A(K + 2, \max x), $$
パート 5 による最後のステップです。したがって、$K + 2$ は $h$ の境界です。

*再帰。* $h = \operatorname{Rec}(f, g)$ と $M$ を少なくとも $f$ と $g$ の境界とする。 $s = \max x$と書きます。 $y$ の帰納法によって次のことを示します。
$$ h(x, y) < A(M + 1, s + y). $$ {#eq:prec-dominate-step}
$y = 0$、$h(x, 0) = f(x) < A(M, s) \le A(M + 1, s)$用。このステップでは、$g$ の引数 $x$、$y$、および $h(x, y)$ はすべて $A(M + 1, s + y)$ より小さくなります。最初の 2 つは最大でも $s + y$ で、パート 1 によって小さくなり、3 つ目は帰納法によって小さくなります。パート 2 までに、
$$ h(x, y + 1) = g(x, y, h(x, y)) < A(M, \max(s, y, h(x, y))) < A(M, A(M + 1, s + y)) = A(M + 1, s + y + 1). $$
では、$t = \max(x, y) = \max(s, y)$ にしてみましょう。続いて$s + y \le 2t < A(2, t)$。 $K = \max(M + 1, 2)$、@eq:prec-dominate-step、およびパート 2 と 5 を使用すると、次のようになります。
$$ h(x, y) < A(M + 1, A(2, t)) \le A(K, A(K, t)) < A(K + 2, t). $$
したがって、$K + 2$ は $h$ の境界です。

$h = \operatorname{Rec}(a, g)$ の場合、$M$ を少なくとも $g$ および少なくとも $a$ の境界にします。次に、すべての $y$ の $h(y) < A(M + 1, y)$: パート 4 による $y = 0$、$h(0) = a < a + 1 \le A(a, 0) \le A(M + 1, 0)$ の場合。したがって、$M + 1$ は $h$ の境界です。
:::

@fig:prec-domination は、階乗に作用する定理を示しています。行 $m = 3$ は $n = 5$ までのみ $n!$ の上に留まり、行 $m = 4$ は $n$ ごとにその上に留まります。

::: figure fig:prec-domination {fig=f5-prec-domination width=1.0}
$\log_2$ スケールの $A$ の 2 行に対する階乗。階乗は、$n \le 5$ では行 $A(3, n) = 2^{n + 3} - 3$ の下にあり、$n = 6$ 以降ではその上にあり、$6! = 720 > A(3, 6) = 509$ になります。行 $m = 4$ は $A(4, 0) = 13$ および $A(4, 1) = 65\,533$ で始まり、その値 $A(4, 2) = 2^{65\,536} - 3$ は $12!$ を超え、はるかに超えています。 @thm:prec-ackermann-dominates は、すべての $n$ に対して $n!$ を上回る行を約束します。
:::

::: theorem thm:prec-ackermann-not-pr (Ackermann-Péter は原始再帰的ではない)
関数 $n \mapsto A(n, n)$ はプリミティブ帰納的ではなく、$A$ もプリミティブ帰納的ではありません。どちらも合計であり、計算可能です。
:::

::: proof
$d(n) = A(n, n)$ がプリミティブ帰納的であると仮定します。 @thm:prec-ackermann-dominates によって、すべての $n$ に対して $d(n) < A(m, n)$ を含む $m$ が存在します。 $n = m$ では $A(m, m) < A(m, m)$ と表示されますが、これは誤りです。 $A$ が原始帰納的であれば、$d = A \circ (\operatorname{proj}^1_1, \operatorname{proj}^1_1)$ も同様になります。どちらも@prop:prec-ackermann-computableで計算可能です。
:::

::: lean thm:prec-ackermann-not-pr
:::

したがって、基本的な再帰関数が計算可能な関数のすべてではありません。 @thm:prec-loop までに、その深さに関係なく、ループ プログラムは $A$ を計算しません。@alg:prec-ackermann のプログラムは、開始時にパス数が不明なループを必要とします。

## リンク: D12 の Union-find

D12 は、独自の関数 $A_0(j) = j + 1$ および $A_k(j) = A_{k - 1}^{(j + 1)}(j)$ (@def:dsu-ackermann) を使用して Union-find 構造を分析し、F5 がそのような関数が計算可能であるが原始帰納的ではないことを示すことを約束しました。その再帰は @eq:prec-ackermann-iterate の形をしていますが、$1$ からではなく $j$ から反復を開始します。

2 つの機能は近いものです。この段落ではD12の機能を$A'_k$と書きます。すべての $k$ およびすべての $j \ge 1$ は $A(k, j) \le A'_k(j)$ であると主張します。 $k = 0$ の場合は両方とも $j + 1$ です。 $k$ のクレームを想定します。 D12 は、$A'_k$ が増加しており (@prop:dsu-ackermann-values)、ここの行 $A_k$ も @prop:prec-ackermann-monotone によって増加していることを証明しました。 $j \ge 1$の場合、
$$ A(k + 1, j) = A_k^{(j + 1)}(1) \le A_k^{(j + 1)}(j) \le {A'_k}^{(j + 1)}(j) = A'_{k + 1}(j). $$
最初のステップでは、$A_k$ が増加していることを使用します。 2 番目では、一度に 1 つのアプリケーションを反復して比較します。$a \le b$ と $a \ge 1$ の場合は、$A_k(a) \le A'_k(a) \le A'_k(b)$ です。

したがって、$k \ge 1$ の $A'_k(k) \ge A(k, k)$、および D12 の対角線 $k \mapsto A'_k(k)$ も原始帰納ではありません。そうであれば、@thm:prec-ackermann-dominates は、すべての $n$ に対して $A'_n(n) < A(m, n)$ を含む $m \ge 1$ を与え、$n = m$、$A(m, m) \le A'_m(m) < A(m, m)$ で与えます。同じ対角線の引数は、少なくとも $A(n, n)$ と同じ速度で成長する関数に適用されます。その逆数は、D12 の逆数 $\alpha$ と同じ理由でゆっくりと増加します。$A(4, 4) \ge A(4, 2) = 2^{65\,536} - 3$ 以降、$A(k, k) \ge n$ を含む最小の $k$ は、すべての $n \le 2^{65\,536} - 3$ に対して最大でも $4$ です。

::: check chk:prec-ackermann
1. @eq:prec-ackermann から $A(1, 2)$ と $A(2, 2)$ を計算し、それらを行と照合します。
2. @alg:prec-ackermann のスタックを入力 $1, 2$ に書き込みます。実行には何歩かかりますか?
3. @thm:prec-ackermann-dominates の証明において、定理は $\operatorname{add} = \operatorname{Rec}(\operatorname{proj}^1_1, \operatorname{succ} \circ \operatorname{proj}^3_3)$ にどの限界を与えますか?より小さい境界は真実ですか?
:::
