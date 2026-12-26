---
title: 名前を使った計算
---

セクション 5.1 の 3 つの条件については、すべての値を手動で見つけました。プログラムは、それぞれの有限のポーズセットとそれぞれの有限の名前に対して同じことを行います。また、強制法定理をテストすることもできます。「$p$ 強制法 $\varphi$」を 2 つの方法で計算し、比較します。プログラムは`examples/F9/names`にあります。関数 `NewPoset` は、ツリーであるポーズセットを構築します。別のポーズの場合は、フィールド `Below` を自分で入力します。

## これはどのモデルですか?

$\mathbb{P}$ を遺伝的に有限な集合として与えられる、非対称順序を持つ有限ポセットとし、$M$ を ZFC の任意の可算推移モデルとする。次に、$\mathbb{P} \in M$、および $\mathbb{P}$ のすべてのサブセットが $M$ にあります。したがって、フィルターは、$\mathbb{P}$ の *すべて* の密なサブセットを満たす場合に限り、$M$ に対して汎用的になります。このようなフィルター $G$ は、$M$ および @thm:fnam-extension のパート 4 の $M[G] = M$ にあります。

$m$ は $m$ の唯一の拡張であるため、密なセットには各最小条件 $m$ が含まれます。そして最小条件の集合は緻密です。したがって、汎用フィルター $G$ には最小条件 $m$ が含まれます。各 $p \in G$ には $m$ と共通の拡張子があり、これは $m$ です。したがって、一般的なフィルターは、最小条件 $m$ に対するセット $\{p : m \le p\}$ です。プログラムはそれらをリストします。

プログラム内の名前は有限です。エントリの有限リストですが、その名前も有限です。それらの値は遺伝的に有限集合です。ステートメントは制限された式であるため、$\mathbf{V}$ で true である場合にのみ、$M[G]$ で true になります。したがって、プログラムは強制法の小さなコピーでは機能しません。有限のポーズセット、有限の名前、および有限の式に対して、この章の強制法関係を計算します。表示できないのは、$M$ にないフィルターです。

## 価値観

値はアッカーマン コード (@thm:zfc-ackermann) として保存されます。 $\emptyset$のコードは$0$で、コード$y$の集合が$x$の要素であれば、$x$のコードの$y$の番号のビットは$1$になります。 $0, 1, 2$ セットにはコード $0, 1, 3$ があります。

::: algorithm alg:fnam-evaluate (名前の価値)
入力: 有限名 $\tau$ とフィルター $G$。出力: $\tau_G$のコード。

1. $v = 0$を設定します。
2. 各エントリ $(\sigma, p) \in \tau$ と $p \in G$:
1. このアルゴリズムを使用して $\sigma_G$ のコード $y$ を計算します。
2. $v$ のビット $y$ を $1$ に設定します。
3. $v$を出します。
:::

$\sigma$ のレベルが $\tau$ より小さいため、再帰は終了します。 2 つのエントリが同じ $y$ を示す場合、ビットは 2 回設定され、値には要素が 1 回含まれます。プログラムでは、`t` は名前で、フィルターはそのビットが条件となる数値です。

```go file=examples/F9/names/names.go region=evaluate
value := uint64(0)
for _, e := range t {
    if filter>>e.Cond&1 == 1 {
        value |= 1 << e.Name.Value(filter)
    }
}
return value
```

セクション 5.1 の 8 つの名前について、プログラムはそこに表を提供します。 @ex:fnam-level-two の名前 $\rho$ の場合、両方のフィルターにコード $3$ が与えられ、これはセット $2$ です。ここでのコードは 64 ビットなので、名前のレベルは最大でも $4$ になります。 $V_4$ の 16 セットすべてのセットにはコード $2^{16} - 1$ があり、さらに 1 レベルには $2^{16}$ ビットが必要です。

## 有界数式の強制法関係

@def:fnam-star の第 5 条にはすべての名前が記載されており、その名前は無限にあります。有界量化子の場合、1 つのドメイン内の名前のみが問題になります。

::: proposition prop:fnam-bounded (有界数量指定子)
$\tau \in M^{\mathbb{P}}$、$\varphi(x)$ を自由変数 $x$ を持つ強制法言語のステートメント、$p \in \mathbb{P}$ とします。

1. 各エントリ $(\sigma, r) \in \tau$ および $q \le p$ および $q \le r$ を含む各 $q$ の $q \Vdash \varphi(\sigma)$ の場合に限り、$p \Vdash \forall x \in \tau\ \varphi(x)$。
2. 次のプロパティを持つ $q \le p$ のセットが $p$ より下に密である場合に限り、$p \Vdash \exists x \in \tau\ \varphi(x)$: $q \le r$ および $q \Vdash \varphi(\sigma)$ を持つエントリ $(\sigma, r) \in \tau$ があります。
:::

::: proof
*パート 1.* $p$ にステートメントを強制法させ、$(\sigma, r) \in \tau$ と $q \le p, r$ にさせます。次に、$q \Vdash \sigma \in \tau$ と $q \Vdash \forall x \in \tau\ \varphi(x)$、つまり $q \Vdash \varphi(\sigma)$ です。逆に、$G$ を $p \in G$ と総称し、$x \in \tau_G$ とします。次に、エントリ $(\sigma, r) \in \tau$ と $r \in G$ の場合は $x = \sigma_G$ です。 $p$ と $r$ の共通拡張 $q \in G$ は、$\varphi(\sigma)$ を強制法します。したがって、$\varphi(x)$ は $M[G]$ で true になります。

*パート 2.* ステートメントは $\neg \forall x \in \tau\ \neg \varphi(x)$ です。 @cor:fnam-rules のルール 2 により、$s \le p$ が $\forall x \in \tau\ \neg \varphi(x)$ を強制法しない場合に限り、$p$ によって強制法されます。パート 1 では、$s \le p$ ごとに $(\sigma, r)$ および $q' \le s, r$ というエントリがあり、$q'$ が $\neg \varphi(\sigma)$ を強制法しないようにしています。次に、一部の $q \le q'$ が $\varphi(\sigma)$ を強制法します。したがって、セットは $p$ より下に密集しています。セットが $p$ よりも低い場合は、$q' = q$ を選択できます。
:::

したがって、有限のポーズセット、有限の名前、および有限の式の場合、各節は有限の数の質問をし、関係を計算できます。

::: algorithm alg:fnam-force (フィルターのない強制的な関係)
入力: 条件 $p$ と有限名を持つ制限されたステートメント。出力: $p$ が強制法する場合は Yes、強制法しない場合は no。文字 $q$ および $s$ は条件を表します。

1. $\sigma = \tau$ の場合: 2 つのドメイン内のすべての $q \le p$ とすべての $\pi$ について、$q$ が $\pi \in \tau$ を強制法するときとまったく同じように、$q$ が $\pi \in \sigma$ を強制法する場合は、「はい」と答えます。
2. $\pi \in \tau$ の場合: 各 $s \le p$ に $q \le s$ と、$q$ が $\pi = \sigma$ を強制法するような $q \le r$ を持つエントリ $(\sigma, r) \in \tau$ がある場合は、「はい」と答えます。
3. $\neg \varphi$ の場合: 「いいえ」の場合は「はい」と答えます。$q \le p$ は $\varphi$ を強制法します。
4. $\varphi \wedge \psi$ の場合: $p$ が両方を強制法する場合は、「はい」と答えます。
5. $\forall x \in \tau\ \varphi(x)$ の場合: @prop:fnam-bounded のパート 1 を使用します。
:::

プログラムには同じケースが 5 つあります。その関数 `each`、`dense`、`all`、および `some` は、「各 $q \le p$ について」、「$p$ よりも密に」、「各エントリについて」、および「一部のエントリについて」を示します。

```go file=examples/F9/names/force.go region=force
switch f := f.(type) {
case Eq:
    same := func(q int, x Name) bool { return P.Forces(q, In{x, f.A}) == P.Forces(q, In{x, f.B}) }
    return P.each(p, func(q int) bool {
        return all(f.A, func(e Entry) bool { return same(q, e.Name) }) &&
            all(f.B, func(e Entry) bool { return same(q, e.Name) })
    })
case In:
    return P.dense(p, func(q int) bool {
        return some(f.B, func(e Entry) bool { return P.Le(q, e.Cond) && P.Forces(q, Eq{f.A, e.Name}) })
    })
case Not:
    return P.each(p, func(q int) bool { return !P.Forces(q, f.F) })
case And:
    return P.Forces(p, f.F) && P.Forces(p, f.G)
case All:
    return P.each(p, func(q int) bool {
        return all(f.T, func(e Entry) bool { return !P.Le(q, e.Cond) || P.Forces(q, f.Body(e.Name)) })
    })
}
```

## 強制法定理のテスト

$\mathbb{1}, a, b, a_1, a_2$の5つの条件でポーズをとります。ここで、$a$ と $b$ は互換性がなく、$\mathbb{1}$ の下にあり、$a_1$ と $a_2$ は互換性がなく、$a$ の下にあります。 $\{\mathbb{1}, a, a_1\}$、$\{\mathbb{1}, a, a_2\}$、$\{\mathbb{1}, b\}$ の 3 つの汎用フィルターがあります。 $\tau = \{(\emptyset, a_1), (\check{1}, b)\}$にしましょう。プログラムはこれらの答えを見つけます。

|ステートメント |それを強制法する条件 |
|---|---|
| $\tau = \check{0}$ | $a_2$ |
| $\check{0} \in \tau$ | $a_1$ |
| $\check{1} \in \tau$ | $b$ |
| $\neg\, \tau = \check{0}$ | $b$、$a_1$ |
| $\tau = \check{0} \vee \check{0} \in \tau$ | $a$、$a_1$、$a_2$ |
| $\exists x \in \tau\ (x = \check{0})$ | $a_1$ |
| $\forall x \in \tau\ (x = \check{0})$ | $a$、$a_1$、$a_2$ |

5 行目の $a$ は、論理和とどちらの部分も強制法的に実行します。各行のセットはブール値です。条件付きでは、より強力な値がすべて含まれ、$a_1$ と $a_2$ が含まれる場合は $a$ が含まれます。

2 番目の計算方法では、定義を使用します。 $p$ は、$p$ を含む汎用フィルターごとに、名前の値に対して $\varphi$ が true の場合に、$\varphi$ を強制法します。テストでは、8 つの名前に関する 3237 個の境界付きステートメントのリストと 5 つの条件すべてについて 2 つの方法を比較します。強制法定理が言うように、それらは常に一致します。

これはプログラムのチェックであり、定理の証明ではありません。有限のポセットの場合、両方の方向が終了します。 $\operatorname{Fn}(\omega, 2)$ の場合、2 番目の方法は数え切れないほど多くのフィルターについて話しており、$M$ では最初の方法のみを読み取ることができます。それがセクション 5.4 と 5.5 の目的です。

::: check chk:fnam-computing
1. $\{(\check{1}, \mathbb{1}), (\check{2}, \mathbb{1})\}$ の値を持つコードはどれですか?
2. 表で、$\tau = \check{1}$ を強制法する条件を見つけます。
3. プログラムが $\mathbb{P}$ のすべての密なサブセットのセットを必要としないのはなぜですか?
:::
