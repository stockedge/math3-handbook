---
title: 再帰的な定義
---

パズルには 1 つのペグにディスクのスタックがあり、一度に 1 枚ずつディスクを別のペグに移動する必要があります。 $a_n$ を $n$ ディスクのスタックの移動数とします。ルールが $a_0 = 0$ と $a_{n+1} = 2a_n + 1$ であるとします。$n + 1$ ディスクを移動するには、一番上の $n$ を遠ざけ、最大のディスクを移動し、その上に $n$ ディスクを戻します。これらの 2 行は、シーケンスの各値を順番に修正します。
$$ a_0 = 0, \quad a_1 = 1, \quad a_2 = 3, \quad a_3 = 7, \quad a_4 = 15, \quad a_5 = 31 . $$
値は 2 の累乗より 1 少ない値であり、帰納法によって証明されます。基本ケース: $a_0 = 0 = 2^0 - 1$。帰納的ステップ: $a_k = 2^k - 1$ の場合は $a_{k+1} = 2(2^k - 1) + 1 = 2^{k+1} - 1$。つまり、$n$ ごとに $a_n = 2^n - 1$ になります。

本書のほとんどのシーケンスを定義する前の値から各値を与えるルール。このセクションではそれらを研究します。

## 再帰による定義

シーケンス $(a_n)_{n \in \mathbb{N}}$ (@def:sequence) の **帰納的定義** により、次の 2 つのことがわかります。

1. 開始値 $a_0$、および
2. $k \in \mathbb{N}$ごとに、$k$と$a_k$から$a_{k+1}$を与えるルール。

一部の帰納的定義では、以下のフィボナッチ数のように、複数の以前の値が使用されます。次に、ルールが到達するまでの数の開始値が与えられます。

そのようなルールはシーケンスを定義しますか?ここには 2 つの疑問が隠されています。ルールに従う順序は存在するのか、そして 1 つだけ存在するのか? 2 番目の質問には短い答えがあります。

::: proposition prop:recursion-unique (再帰的定義には 1 つの解決策があります)
$(a_n)$ と $(b_n)$ を $a_0 = b_0$ を持つ 2 つのシーケンスとする。 $g$ を関数とし、$k \in \mathbb{N}$ ごとに $a_{k+1} = g(k, a_k)$ と $b_{k+1} = g(k, b_k)$ を仮定します。次に、$n \in \mathbb{N}$ ごとに $a_n = b_n$ になります。
:::

::: proof
$n$ の誘導により。基本ケースの $a_0 = b_0$ は仮定です。 $a_k = b_k$の場合は$a_{k+1} = g(k, a_k) = g(k, b_k) = b_{k+1}$。
:::

::: lean prop:recursion-unique
:::

最初の質問である存在には証明は必要ないようです。$a_0$、次に $a_1$、次に $a_2$ を計算して、続けてください。ただし、「続行」は注意が必要な部分です。$\mathbb{N}$ の関数はペアのセット (@def:function) であり、1 つのセットがすべてのペアを一度に保持することを示す必要があります。第 11 章では、集合論の公理からこの集合を構築します。それまでは、帰納的定義を自由に使用しており、それぞれが最大 1 つのシーケンスを与えることがわかっています。

## 和、積、べき乗

「$1 + 2 + \dots + n$」のドットは、読者にパターンを推測するよう求めます。帰納的な定義により推測が排除されます。

::: definition def:sum-notation
$a_1, a_2, a_3, \dots$ を数字とします。 **合計表記** $\sum_{i=1}^{n} a_i$ は、$n$ の再帰によって定義されます。
$$ \sum_{i=1}^{0} a_i = 0, \qquad \sum_{i=1}^{k+1} a_i = \left( \sum_{i=1}^{k} a_i \right) + a_{k+1} . $$
「$i$の1から$n$までの$a_i$の合計」と読みます。
:::

つまり、$\sum_{i=1}^{3} a_i = ((0 + a_1) + a_2) + a_3$、つまり $a_1 + a_2 + a_3$ です。項のない合計は 0、つまり空の合計です。空の合計では、恒等式 $\sum_{i=1}^{n} i = n(n + 1)/2$ は $n = 0$ にも当てはまります。文字 $i$ は、量化子の変数と同様に、バインドされた変数です。$\sum_{i=1}^{n} i^2$ と $\sum_{j=1}^{n} j^2$ は同じ数値です。同じ定義は、$\sum_{i=0}^{n}$ や $\sum_{i=m}^{n}$ などの他の制限でも機能します。この表記では、@prop:finite-geometric-sum は $\sum_{i=0}^{n} r^i = (r^{n+1} - 1)/(r - 1)$ と読み取られます。

::: definition def:product-notation
**製品表記** $\prod_{i=1}^{n} a_i$ は次のように定義されます。
$$ \prod_{i=1}^{0} a_i = 1, \qquad \prod_{i=1}^{k+1} a_i = \left( \prod_{i=1}^{k} a_i \right) \cdot a_{k+1} . $$
:::

空の積は 0 ではなく 1 です。空の合計が 0 であるのと同じ理由です。0 を加算しても何も変化しないのと同様に、1 を乗算しても何も変化しません。検出力は同じパターンに適合します: $x^0 = 1$ と $x^{k+1} = x^k \cdot x$。ルール $x^{m+n} = x^m x^n$ および $(x^m)^n = x^{mn}$ の後に、$n$ (@exr:ind-power-laws) の帰納法が続きます。

::: definition def:factorial
$n \in \mathbb{N}$ の **階乗**は、$0! = 1$ と $(k + 1)! = (k + 1) \cdot k!$ によって定義されます。つまり$n! = \prod_{i=1}^{n} i$。
:::

最初の値は $1, 1, 2, 6, 24, 120, 720$ です。急速に成長します: $10! = 3628800$、$20!$ はおよそ $2.4 \cdot 10^{18}$ です。 64 ビットのコンピューター ワードは $20!$ を保持しますが、$21!$ は保持しません。 Go では、定義は値 $k!$ を保持し、それに次の $k$ を乗算するループになります。

```go file=examples/F1/recursion/recursion.go region=factorial
f := uint64(1) // 0! = 1
for k := 1; k <= n; k++ {
    f *= uint64(k) // k! = k * (k-1)!
}
return f
```

## フィボナッチ数列

1202年、後にフィボナッチと呼ばれることになるピサのレオナルドは、算術の本にウサギに関するパズルを載せました。ウサギの各つがいは、2 か月目以降、毎月新しいつがいを与えます。 $n$ か月後には何足ありますか?答えは次のシーケンスです。

::: definition def:fibonacci
The **Fibonacci numbers** $F_n$ are defined by
$$ F_0 = 0, \qquad F_1 = 1, \qquad F_{k+2} = F_{k+1} + F_k \text{ for each } k \in \mathbb{N} . $$
:::

ルールは 2 桁戻るため、定義では 2 つの開始値が与えられます。最初の値は次のとおりです。

| $n$ | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| $F_n$ | 0 | 1 | 1 | 2 | 3 | 5 | 8 | 13 | 21 | 34 | 55 |

以前の 2 つの値を使用するルールでは、最大でも 1 つのシーケンスも定義されます。2 つのシーケンスがそれに従っており、0 と 1 で一致する場合、強い帰納法により、それらがどこでも一致することが示されます。 Here is a fact with a picture, @fig:fibonacci-squares.

::: proposition prop:fibonacci-squares (A sum of squares of Fibonacci numbers)
各 $n \in \mathbb{N}$ について、
$$ F_1^2 + F_2^2 + \dots + F_n^2 = F_n F_{n+1} . $$
:::

::: proof
$n$ の誘導により。 $n = 0$ の場合、左側は空の合計 0、右側は $F_0 F_1 = 0$ です。 Assume the claim for $k$.それから
$$ \sum_{i=1}^{k+1} F_i^2 = F_k F_{k+1} + F_{k+1}^2 = F_{k+1} (F_k + F_{k+1}) = F_{k+1} F_{k+2} , $$
which is the claim for $k + 1$.
:::

::: figure fig:fibonacci-squares {fig=f1-fibonacci-squares width=0.56}
辺が $1, 1, 2, 3, 5, 8$ の正方形は 8 × 13 の長方形を埋めるため、$1 + 1 + 4 + 9 + 25 + 64 = 8 \cdot 13 = 104$ となります。新しい正方形はそれぞれ、その前の長方形の長辺に配置されます。
:::

The figure shows the inductive step. $F_{k+1}$×$F_k$の長方形は、長辺が$F_{k+1}$の正方形となり、$F_k + F_{k+1} = F_{k+2}$×$F_{k+1}$の長方形になります。

表は、フィボナッチ数が増加することを示していますが、2 のべき乗よりもゆっくりと増加します。次の限界の証明では、2 つの基本ケースを使用した強力な帰納法が使用されます。

::: proposition prop:fibonacci-bound (A bound on the Fibonacci numbers)
$n \in \mathbb{N}$、$F_n < 2^n$ごとに。
:::

::: proof
By strong induction. Base cases: $F_0 = 0 < 1 = 2^0$ and $F_1 = 1 < 2 = 2^1$. Inductive step: let $k \geq 1$ and assume $F_j < 2^j$ for each $j \leq k$.それから
$$ F_{k+1} = F_k + F_{k-1} < 2^k + 2^{k-1} < 2^k + 2^k = 2^{k+1} . $$
The step uses $k - 1$, which is in the range because $k \geq 1$. So it covers each $n \geq 2$, and the base cases cover 0 and 1.
:::

## Computing by recursion

帰納的定義もプログラムです。 Written as it stands, the definition of $F_n$ becomes a function that calls itself twice:

```go file=examples/F1/recursion/recursion.go region=fib-rec
*calls++
if n < 2 {
    return uint64(n) // F_0 = 0, F_1 = 1
}
return FibRec(n-1, calls) + FibRec(n-2, calls)
```

The function is correct, by @prop:recursion-unique: it obeys the rule and the start values, so it returns $F_n$. But it is slow. The call for $F_5$ calls $F_4$ and $F_3$, the call for $F_4$ calls $F_3$ again, and so on. The counter `calls` counts the calls. Let $c_n$ be the count for $F_n$. Then $c_0 = c_1 = 1$ and $c_{k+2} = 1 + c_{k+1} + c_k$.

::: proposition prop:ind-fib-calls (The cost of the recursion)
For each $n \in \mathbb{N}$, the recursive function makes $c_n = 2F_{n+1} - 1$ calls.
:::

::: proof
By strong induction. For $n = 0$ and $n = 1$: $2F_1 - 1 = 1$ and $2F_2 - 1 = 1$. For $k + 2$ with $k \in \mathbb{N}$, assume the claim for $k$ and $k + 1$.それから
$$ c_{k+2} = 1 + (2F_{k+2} - 1) + (2F_{k+1} - 1) = 2(F_{k+2} + F_{k+1}) - 1 = 2F_{k+3} - 1 . $$
:::

So the function makes more calls than the size of the answer: for $F_{30} = 832040$ it makes $2F_{31} - 1 = 2692537$ calls. A better method keeps the last two values and moves along the sequence.

::: algorithm alg:fib-iter (Fibonacci numbers by iteration)
1. given $n \in \mathbb{N}$
2. $(a, b) = (0, 1)$を設定
3. repeat $n$ times
4. | $(a, b) = (b, a + b)$を設定
5. $a$を返す
:::

After $k$ rounds of the loop, $(a, b) = (F_k, F_{k+1})$. This is a claim about each $k$, and induction on $k$ proves it: it holds for $k = 0$, and one round turns $(F_k, F_{k+1})$ into $(F_{k+1}, F_k + F_{k+1}) = (F_{k+1}, F_{k+2})$. A statement that stays true at each round of a loop is a loop invariant, and induction is how you prove one.囲碁では:

```go file=examples/F1/recursion/recursion.go region=fib-iter
a, b := uint64(0), uint64(1) // (F_0, F_1)
for k := 0; k < n; k++ {
    a, b = b, a+b // (F_k, F_{k+1}) becomes (F_{k+1}, F_{k+2})
}
return a
```

The loop does $n$ additions. With 64-bit words it computes $F_n$ up to $F_{93} = 12200160415121876738$; $F_{94}$は適合しません。

::: pitfall pit:ind-bad-recursion
A rule defines a sequence by recursion only if it gives each value from earlier values, and if it has enough start values. The rule $a_{k+2} = a_{k+1} + a_k$ with the single start value $a_0 = 0$ does not fix a sequence: the zero sequence obeys it, and so do $(F_n)$ and $(2F_n)$. The rule $a_n = a_{2n} - n$ gives $a_n$ from a later value. It says $a_2 = a_1 + 1$ and $a_4 = a_2 + 2$, but nothing fixes $a_1$, $a_3$ or $a_5$, so many sequences obey it. Before you use a recursive definition, write it so that each value comes from earlier ones, and count the start values that the rule needs.
:::

::: check chk:ind-recursion
1. Compute $\sum_{i=1}^{4} i^3$ and $\prod_{i=1}^{4} (2i - 1)$.
2. What is $\sum_{i=5}^{4} i$, by the convention of the empty sum?
3. Compute $F_{11}$ and $F_{12}$, and check @prop:fibonacci-squares for $n = 6$.
4. How many calls does the recursive function make for $F_{10}$?
:::
