---
title: 数値が小さい RSA
---

アリスは、誰でもメッセージを読むことができるインターネット経由でボブに秘密の番号を送信したいと考えています。アリスとボブは会ったことがないため、秘密コードを共有しません。ボブはメッセージを暗号化する方法を全世界に伝え、それでもそれを読むことができる唯一の人になることができるでしょうか? 1977 年、ロン リベスト、アディ シャミール、レナード エイドルマンは方法を見つけました。この章の定理のみを使用し、今日のインターネット上のトラフィックの多くを保護します。

## スキーム

ボブは 3 つのステップでロックと秘密を作ります。

1. 彼は 2 つの異なる素数 $p$ と $q$ を選択し、$n = pq$ と $\varphi(n) = (p - 1)(q - 1)$ を計算します。
2. 彼は、$\gcd(e, \varphi(n)) = 1$ を使用して指数 $e$ を選択します。
3. 彼は、$1 \leq d < \varphi(n)$ を使用して、$e$ モジュロ $\varphi(n)$ (@prop:inverse-mod-n) の逆 $d$ を計算します。

$(n, e)$ のペアは、ボブの **公開キー** です。彼はそれを出版します。 $p$、$q$、$d$という数字は彼の秘密です。メッセージ $m$ を $0 \leq m < n$ とともに送信するには、アリスは次のように計算します。
$$ c = m^e \bmod n $$
そして$c$を送信します。ボブは $c^d \bmod n$ を計算し、次の命題はこれが $m$ であることを示します。このスキームは、3 人の発明者の頭文字をとって **RSA** と呼ばれます。

::: example ex:pc-rsa-small (小さな RSA キー)
ボブは $p = 61$ と $q = 53$ を選択します。次に$n = 3233$と$\varphi(n) = 60 \cdot 52 = 3120$。彼は、素数で 3120 を除算しない $e = 17$ を選択します。$d$ を見つけるために、Euclid のアルゴリズム $3120 = 183 \cdot 17 + 9$、$17 = 1 \cdot 9 + 8$、および $9 = 1 \cdot 8 + 1$ を実行します。逆にすると、$1 = 2 \cdot 3120 - 367 \cdot 17$なので、$d \equiv -367 \equiv 2753 \pmod{3120}$になります。チェック：$17 \cdot 2753 = 46801 = 15 \cdot 3120 + 1$。

アリスは $m = 65$ を送信したいと考えています。彼女は $65^{17} \bmod 3233 = 2790$ を 2 乗と乗算 (@alg:modpow) で計算し、2790 を送信します。ボブは $2790^{2753} \bmod 3233 = 65$ を計算します。 @fig:rsa-flow は誰が何を知っているかを示します。
:::

::: figure fig:rsa-flow {fig=f1-rsa-flow width=0.95}
RSA の例。ボブは $(3233, 17)$ を公開します。アリスは、$m = 65$ を $c = 65^{17} \bmod 3233 = 2790$ として暗号化し、破線のボックス内のオープン チャネルを介して送信し、誰でも読み取ることができます。ボブはそれを $d = 2753$ で復号します。ボブだけがボックスの下の秘密を知っています: $p = 61$、$q = 53$、$d$。
:::

## なぜ効果があるのか

::: proposition prop:pc-rsa-correct (RSA は正しく復号化されます)
$p \neq q$ を素数、$n = pq$、$ed \equiv 1 \pmod{(p - 1)(q - 1)}$ を $e, d \geq 1$ とします。次に、整数 $m$ ごとに $m^{ed} \equiv m \pmod{n}$ になります。
:::

::: proof
$ed = 1 + k(p - 1)(q - 1)$ を $k \geq 0$ と書きます。まず、$m^{ed} \equiv m \pmod{p}$ を 2 つのケースで示します。

$p \mid m$ の場合、両側は $\equiv 0 \pmod{p}$ になります。

$p \nmid m$ の場合、フェルマーの小定理 (@thm:fermat-little) により $m^{p-1} \equiv 1 \pmod{p}$ になります。それで
$$ m^{ed} = m \cdot \left(m^{p-1}\right)^{k(q-1)} \equiv m \cdot 1 = m \pmod{p} . $$
同じく$m^{ed} \equiv m \pmod{q}$。したがって、$m^{ed}$ と $m$ はどちらも $x \equiv m \pmod{p}$、$x \equiv m \pmod{q}$ のペアを解決します。素数 $p$ と $q$ は互いに素であるため、@thm:chinese-remainder の一意性により $m^{ed} \equiv m \pmod{pq}$ が得られます。
:::

::: lean prop:pc-rsa-correct
:::

したがって、ボブは $c^d = (m^e)^d = m^{ed} \equiv m \pmod{n}$ を取得し、$0 \leq m < n$ なので、残りは $m$ 自体になります。ボブの 3 つのステップとアリスとボブの計算はショート プログラムです。電源は@sec:fermat-eulerのパッケージを使用しています。

```go file=examples/F1/rsa/rsa.go region=keygen
// NewKey makes a key from two different primes p and q and an exponent e. The
// secret exponent d is the inverse of e modulo (p-1)(q-1), so e must be
// coprime to (p-1)(q-1). NewKey does not check that p and q are prime.
func NewKey(p, q, e uint64) (Key, error) {
    phi := (p - 1) * (q - 1)
    d, ok := inverse(e, phi)
    if !ok {
        return Key{}, errors.New("rsa: e has no inverse modulo (p-1)(q-1)")
    }
    return Key{N: p * q, E: e, D: d}, nil
}
```

```go file=examples/F1/rsa/rsa.go region=crypt
// Encrypt turns a message 0 <= m < N into m^E mod N. Anyone can do this.
func (k Key) Encrypt(m uint64) uint64 { return modpow.Pow(m, k.E, k.N) }

// Decrypt turns c back into c^D mod N. Only the owner of D can do this.
func (k Key) Decrypt(c uint64) uint64 { return modpow.Pow(c, k.D, k.N) }
```

## なぜ安全だと考えられるのか

$n$ と $e$ は誰もが知っています。 $d$ を見つけるには、攻撃者は $\varphi(n)$ を必要とします。攻撃者が $\varphi(n) = n - p - q + 1$ を知っている場合、攻撃者は $p + q$ と $pq$ を知っており、$p$ と $q$ は 2 次方程式の根です。したがって、$\varphi(n)$ を見つけるのは、$n$ を因数分解するのと同じくらい難しいです。 $n = 3233$の場合、@prop:pc-trial-divisionのトライアル部門はすぐに$61$を見つけます。それぞれ 300 桁の素数の場合、$n$ には約 600 桁があり、これを人間の生涯で因数分解できる既知の方法はありません。しかし、ファクタリングが難しいことは誰も証明していません。 RSA の安全性は、多くの人が迅速な方法を見つけられなかったことに基づいた信念です。それは定理ではありません。

::: pitfall pit:pc-rsa-toy
実際のデータを保護するために、このセクションのスキームや Go パッケージを使用しないでください。小さな素数は試し割りですぐに見つかります。大きな素数でも十分ではありません。アリスが同じショート メッセージを 2 回送信すると、同じ $c$ が返されます。 $m$ が小さい場合、$m^e$ は $n$ より小さい可能性があり、通常の $e$ 番目のルートは $m$ を回復します。実際のシステムは各メッセージにランダムなパディングを追加し、公開された標準に従います。 Go パッケージの上部のコメントにも同じことが書かれています。
:::

::: check chk:pc-rsa
1. ボブは、$p = 5$、$q = 11$、および $e = 3$ を選択します。 $n$、$\varphi(n)$、$d$ を見つけます。 $m = 2$ を暗号化し、その結果を復号します。
2. なぜ $e$ は $\varphi(n)$ と互いに素でなければならないのですか?
3. @prop:pc-rsa-correct の証明に $p \mid m$ というケースが必要なのはなぜですか? $0 < m < 3233$ を 61 で割り切れるメッセージ $m$ にします。
:::
