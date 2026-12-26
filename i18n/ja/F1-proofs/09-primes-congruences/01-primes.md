---
title: 素数とユークリッドの補題
---

12個のカウンターを長方形に配置します。これにはいくつかの方法があります。12 個の 1 行、6 個の 2 行、または 4 個の 3 行です。今度は 7 つのカウンターを取ります。唯一の長方形は 7 が 1 行に並んだものです。2 つ以上のカウンタが 2 行以上並んで長方形を作らない 7 のような数字は素数です。

## 素数

::: definition def:prime (素数)
自然数 $p$ は、$p \geq 2$ であり、$p$ の正の約数が 1 と $p$ のみである場合、**素数** になります。素数ではない自然数 $n \geq 2$ は **合成** です。
:::

したがって、$n \geq 2$ は、自然数 $a$ および $b$ の $n = ab$ と $1 < a < n$ および $1 < b < n$ を組み合わせたときに正確に合成されます。 $n$ に 1 と $n$ 以外の正の約数 $a$ がある場合、$n = ab$ および $b = n / a$ も厳密に 1 と $n$ の間にあります。

::: example ex:pc-small-primes (小さな素数)
- 30 未満の素数は、2、3、5、7、11、13、17、19、23、29 です。
- 2 は唯一の偶数素数です。各偶数 $n > 2$ は $1 < 2 < n$ と約数 2 を持ちます。
- $91 = 7 \cdot 13$ は複合ですが、一見プライムに見えます。
- 1 は素数でも合成でもない。定義では $p \geq 2$ が要求されます。
:::

97 のような数値が素数かどうかをどのようにテストしますか? 2 から 96 までの各約数を試すことができます。次の命題は、はるかに早く停止できることを示しています。

::: proposition prop:pc-trial-division (トライアル部門)
$n \geq 2$ が複合の場合、$n$ は $p^2 \leq n$ との素数 $p$ を持ちます。
:::

::: proof
$n = ab$ を $1 < a \leq b < n$ と書きます。次に$a^2 \leq ab = n$。数値 $a \geq 2$ には素数 $p$ (@ex:ind-prime-divisor) と $p \leq a$ があるため、$p^2 \leq a^2 \leq n$ になります。 $p \mid a$と$a \mid n$なので、$p \mid n$も。
:::

::: lean prop:pc-trial-division
:::

97 の場合、$11^2 = 121$ 以降、$p^2 \leq 97$ の素数は 2、3、5、7 になります。どれも 97 を割らないので、97 は素数です。 91 の場合、テストは 4 回目の試行で $7 \mid 91$ を検出します。

## エラトステネスのふるい

$n$ までのすべての素数をリストするには、各数値をテストするよりも合成数値に取り消し線を引いた方が速いです。これは、章の冒頭で出会った**エラトステネスのふるい**です。

::: algorithm alg:sieve (エラトステネスのふるい)
1. given $n \geq 2$
2. $2, 3, \dots, n$ という数字を書きます。取り消し線はありません
3. $p = 2, 3, \dots, n$用
4. | $p$ に取り消し線が引かれていない場合、$p$ は素数です。 $p^2, p^2 + p, p^2 + 2p, \dots$ を取り消して $n$ まで
5. 取り消し線が引かれていない数字を返します
:::

取り消し線が $p^2$ から始まるのはなぜですか? $kp$ と $2 \leq k < p$ の小さい倍数は、$p$ よりも小さい素因数を持つため、以前のラウンドですでに取り消し線が引かれています。同じ理由で、$p^2 > n$ のラウンドでは何も取り消されません。 $n = 100$ の場合、@fig:sieve-100 が示すように、作業は $p = 7$ の後に終了します。アルゴリズムは正しいです。数字に取り消し線が付くのは、$kp$ と $k \geq 2$ が複数ある場合のみなので、複合となります。各複合 $n$ は、その最小素因数のラウンドで取り消されます。囲碁では:

```go file=examples/F1/sieve/sieve.go region=sieve
// Primes returns the primes p with 2 <= p <= n, in increasing order.
func Primes(n int) []int {
    crossed := make([]bool, n+1)
    var primes []int
    for p := 2; p <= n; p++ {
        if crossed[p] {
            continue
        }
        primes = append(primes, p)
        for m := p * p; m <= n; m += p {
            crossed[m] = true
        }
    }
    return primes
}
```

同じパッケージでは、試験区分ごとに数値を因数分解します。

```go file=examples/F1/sieve/sieve.go region=factor
// Factor returns the prime factors of n >= 2, in increasing order and with
// repeats: Factor(360) is [2 2 2 3 3 5]. It tries the divisors d with
// d*d <= n, since a number with no such divisor is prime.
func Factor(n int) []int {
    var fs []int
    for d := 2; d*d <= n; d++ {
        for n%d == 0 {
            fs = append(fs, d)
            n /= d
        }
    }
    if n > 1 {
        fs = append(fs, n)
    }
    return fs
}
```

## ユークリッドの補題

これがこの章の残りの部分の基礎となる素数の性質です。素数ではない数値から始めてください。数字の 6 は $4 \cdot 9 = 36$ を割りますが、6 は 4 も 9 も割りません。6 の約数 2 は 4 にあり、約数 3 は 9 にあります。素数はこの方法では分割できません。

::: theorem thm:euclid-lemma (ユークリッドの補題)
$p$ を素数とし、$a$ と $b$ を整数とします。 $p \mid ab$ の場合は、$p \mid a$ または $p \mid b$。
:::

::: proof
$p \mid ab$ と $p \nmid a$ だとします。数値 $\gcd(p, a)$ は $p$ の正の約数であるため、1 または $p$ になります。 $p \nmid a$なので、$p$ではありません。したがって、$\gcd(p, a) = 1$、@lem:div-coprime-divides は $p \mid b$ になります。
:::

これは、**ユークリッドの補題**、原論第 7 巻の命題 30 です。ベズーのアイデンティティが第 8 章で機能したため、証明は短いです。テスト: $7 \mid 8 \cdot 35$、7 は 35 を割ります。補助定理は、2 つの因数のうちの 1 つが 7 の倍数でなければならないことを示しており、そのとおりです。

ユークリッドの補題は素数を説明します。素数ではない数値 $n \geq 2$ は素数に合格しません。 $n = ab$ を $1 < a, b < n$ と書きます。次に、$n \mid ab$ですが、$0 < a, b < n$以降は$n \nmid a$と$n \nmid b$です。これは一般的に6、4、9の例です。

補題は 3 つ以上の因子の積に拡張されます。

::: corollary cor:pc-euclid-many (プライムおよびロング製品)
$p$ を素数とする。 $p \mid a_1 a_2 \cdots a_k$ の場合、一部の $i$ については $p \mid a_i$。特に、$p$ が素数 $q_1 q_2 \cdots q_k$ の積を除算する場合、一部の $i$ については $p = q_i$ になります。
:::

::: proof
$k$ の誘導により。 $k = 1$ については、証明できるものは何もありません。 $k \geq 1$ とし、$p \mid (a_1 \cdots a_k) a_{k+1}$ とする。 @thm:euclid-lemma、$p \mid a_1 \cdots a_k$、または $p \mid a_{k+1}$ による。最初のケースでは、帰納法仮説により、$p \mid a_i$ を含む $i \leq k$ が得られます。 2 番目の部分では、$q_i$ 素数を含む $p \mid q_i$、および $p \geq 2$、つまり $p = q_i$。
:::

::: pitfall pit:pc-one-not-prime
1 を素数として数えないでください。その理由は気まぐれではありません。 1 が素数の場合、$6 = 2 \cdot 3 = 1 \cdot 2 \cdot 3 = 1 \cdot 1 \cdot 2 \cdot 3$ は 3 つの異なる素因数分解となり、@sec:unique-factorization の一意性は失われます。この本の素数が正であることにも注意してください。 $-7$ という数値はユークリッドの補題の性質を持っていますが、これを素数の負数と呼びます。
:::

::: check chk:pc-primes
1. 51、53、57、59 のうちどれが素数ですか?
2. 199 が素数であることを証明するにはどの素数を試さなければなりませんか?
3. 整数 $a$ および $b$ を $10 \mid ab$、$10 \nmid a$、および $10 \nmid b$ で検索します。これが @thm:euclid-lemma と矛盾しないのはなぜですか?
4. $p$ を素数とします。 $p \mid a^2$ の場合は $p \mid a$ であることを証明します。
:::
