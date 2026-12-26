---
title: 「プリミティブ再帰述語」
---

「$x$ は素数ですか?」などのテストは、値 $0$ および $1$ を持つ関数です。第 1 章では、その指標関数が計算可能な場合に決定可能な集合 (@def:rgm-decidable) と呼ばれました。このセクションでは、どのテストが基本的な帰納的であるかを尋ね、数論の通常のテストが、制限された形式の検索と組み合わせて行われることを発見します。

::: definition def:prec-bounded-minimization (プリミティブ再帰述語、有界最小化)
述語 $P \subseteq \mathbb{N}^k$ は、インジケーター関数 $\chi_P$ が、$P(x)$ が成立する場合は $\chi_P(x) = 1$、それ以外の場合は $\chi_P(x) = 0$ がプリミティブ帰納的である場合、**プリミティブ再帰述語**です。

述語 $P \subseteq \mathbb{N}^{k + 1}$ の場合、$P$ の **有界最小化** は関数です。
$$ \mu y \le z \, [P(x, y)] = \begin{cases} \text{the least } y \le z \text{ with } P(x, y) & \text{if there is one,} \\ z + 1 & \text{otherwise,} \end{cases} $$
$k + 1$ 引数 $x$ および $z$ の。
:::

::: lean def:prec-bounded-minimization
:::

有界最小化は遅くとも $z$ で停止する検索なので、常に値を持ちます。値 $z + 1$ は、検索が失敗したことを報告します。第 4 章では境界がなくなり、検索が永久に実行される可能性があります。

## 閉店ルール

::: theorem thm:prec-closure (Closure rules) {lean="none: the proof is long and is left to a later pass"}
$f \colon \mathbb{N}^{k + 1} \to \mathbb{N}$ と $b \colon \mathbb{N}^k \to \mathbb{N}$ を基本的な再帰関数とし、$P, Q$ を基本的な再帰述語とします。

1. 有界和 $\sum_{y < z} f(x, y)$ と有界積 $\prod_{y < z} f(x, y)$ は、$x$ と $z$ の原始帰納関数です。
2. 述語 $\neg P$、$P \wedge Q$、および $P \vee Q$、およびリレーション $x = y$、$x < y$、および $x \le y$ は、プリミティブ帰納的です。
3. $x$ と $z$ の述語 $\exists y < z \, P(x, y)$ と $\forall y < z \, P(x, y)$ は基本帰納的であり、$y \le z$ の形式も同様です。
4. ケース別の定義: $P_1, \dots, P_n \subseteq \mathbb{N}^k$ が原始帰納述語であり、その各 $x$ が 1 つだけを満たす場合、および $f_1, \dots, f_n$ が原始帰納である場合、$P_i(x)$ が成立するときに $f_i(x)$ に等しい関数は原始帰納です。
5. 有界最小化 $\mu y \le z \, [P(x, y)]$ は基本帰納的であり、$x \mapsto \mu y \le b(x) \, [P(x, y)]$ も同様です。
:::

::: proof
1. $s(x, z) = \sum_{y < z} f(x, y)$ にしましょう。次に、$s(x, 0) = 0$ と $s(x, z + 1) = s(x, z) + f(x, z)$、つまり原始的な再帰です。製品は先頭の$1$とステップ内の製品は同じです。
2. $\chi_{\neg P} = 1 \mathbin{\dot -} \chi_P$、$\chi_{P \wedge Q} = \chi_P \cdot \chi_Q$、および $P \vee Q$ は $\neg(\neg P \wedge \neg Q)$ です。リレーション $x = y$ にはインジケーター $\overline{\operatorname{sg}}(|x - y|)$ があり、リレーション $x < y$ には $\operatorname{sg}(y \mathbin{\dot -} x)$ があり、$x \le y$ には $x < y \vee x = y$ があります。これらはすべて@prop:prec-arithmeticの機能の合成です。
3. $\exists y < z \, P(x, y)$ にはインジケーター $\operatorname{sg}\bigl(\sum_{y < z} \chi_P(x, y)\bigr)$ があり、$\forall y < z \, P(x, y)$ にはインジケーター $\prod_{y < z} \chi_P(x, y)$ があります。 $y \le z$ の場合は、$z$ を $z + 1$ に置き換えます。
4. 1 つの $i$ では $\chi_{P_i}(x)$ が $1$ であり、他のものでは $P_i(x)$ と $0$ であるため、関数は $\sum_{i = 1}^{n} f_i(x) \cdot \chi_{P_i}(x)$ です。
5. 私たちは次のように主張します
$$ \mu y \le z \, [P(x, y)] = \sum_{w \le z} \prod_{y \le w} \bigl(1 \mathbin{\dot -} \chi_P(x, y)\bigr). $$ {#eq:prec-mu-sum}
$w$ の積は、$P(x, y)$ を満たす $y \le w$ がない場合は $1$、それ以外の場合は $0$ になります。 $y_0$ が $P(x, y)$ と最小の $y \le z$ である場合、積はちょうど $w < y_0$ の $1$ となるため、合計は $y_0$ になります。そのような $y$ が存在しない場合、すべての製品は $1$ となり、合計は $z + 1$ になります。パート 1 と 2 により、右側は原始帰納的になります。バインドされた $b(x)$ の場合は、$b$ で構成します。
:::

このルールにより、日常の数学の言語で原始的な帰納的定義、つまり接続詞、限界のある量化子、場合、および「そのような限界までの最小の $y$」を書くことができます。 F2 の有界式 (@def:pa-delta-zero) は、接続詞と有界量化子 $\exists y < t$ および $\forall y < t$ によって、原子式 $s = t$ および $s < t$ から構築されます。算術の用語 $t$ は、$0$、後続の $+$、$\cdot$ の合成を表すため、原始帰納的であり、束縛された $t$ は原始帰納束縛 $b(x)$ です。したがって、パート 2 と 3 により、$\mathbb{N}$ で有界数式が定義するすべてのセットは、基本的な再帰述語になります。

## 割り算と素数

$d \ge 1$ の場合、$x$ の $d$ による商と余りは次のようになります。
$$ \operatorname{quot}(x, d) = \mu q \le x \, [\, x < (q + 1) \cdot d \,], \qquad \operatorname{rem}(x, d) = x \mathbin{\dot -} d \cdot \operatorname{quot}(x, d), $$
$q = \operatorname{quot}(x, d)$ は最小 $q$ で $x < (q + 1)d$ であり、最大 $x$ であるためです。 $d = 0$ の場合、これらの式は $x + 1$ と $x$ を与えます。固定の選択であれば何でも構いません。これらを使用すると、$\operatorname{rem}(x, d) = 0$ のときに、$d \ge 1$ が $x$ を正確に除算します。

::: proposition prop:prec-nth-prime (Primes) {lean="none: Mathlib has no proof that the n-th prime is primitive recursive"}
以下は基本的な帰納的です。

1. 述語「$x$ は素数」。
2. 関数 $n \mapsto p_n$。$p_0 = 2$、$p_1 = 3$、$p_2 = 5, \dots$ は素数を昇順にリストします。
3. $x$ の $p$ の指数 $\operatorname{ex}(p, x)$、$p \ge 2$ および $x \ge 1$ の場合は $p^e$ が $x$ を割るような最大の $e$、$x = 0$ または $p \le 1$ の場合は $0$。
:::

::: proof
1. $x \ge 2$ および $\forall d < x \, [\, d \le 1 \vee \operatorname{rem}(x, d) \ne 0 \,]$ の場合、$x$ は正確に素数になります。これは、プリミティブな再帰述語に対する有界量化子です。
2. $p$ を素数とします。すべての素数 $q \le p$ は $p!$ を除算するため、余り $1$ が $p! + 1$ に残ります。数値 $p! + 1 \ge 2$ には素因数がありますが、素因数の 1 つではないため、$p$ より大きく、最大でも $p! + 1$ の素数になります。したがって、$p$ の次の素数は次のようになります。
$$ \operatorname{next}(p) = \mu y \le p! + 1 \, [\, y > p \wedge y \text{ prime} \,], $$
プリミティブ再帰境界を使用した有界最小化。次に、$p_0 = 2$ と $p_{n + 1} = \operatorname{next}(p_n)$、再帰 $\operatorname{Rec}(2, g)$ と $g(n, p) = \operatorname{next}(p)$。
3. $p \ge 2$ と $x \ge 1$ の場合、$p^e > e$ があるため、$p^{x + 1}$ は $x$ を除算せず、指数は最大 $x$ になります。したがって、$\operatorname{ex}(p, x) = \mu e \le x \, [\, \operatorname{rem}(x, p^{e + 1}) \ne 0 \,]$、およびケース別の定義により、$x = 0$ または $p \le 1$ の場合に値 $0$ が設定されます。
:::

@fig:prec-bounded は $\operatorname{next}(7)$ の検索を描画します。束縛された $7! + 1 = 5041$ は答え $11$ よりはるかに上ですが、束縛が存在するだけで十分です。検索は最初のヒットで停止します。

::: figure fig:prec-bounded {fig=f5-prec-bounded width=1.0}
$y = 0, 1, 2, \dots$ のスキャンとしての有界最小化 $\mu y \le 7! + 1 \, [\, y > 7 \wedge y \text{ prime} \,]$。素数 $2$、$3$、$5$、および $7$ はテスト $y > 7$ に不合格となり、数値 $8$、$9$、および $10$ は素数ではないため、スキャンは $11$ で停止します。スキャンは、より小さいすべての $y$ が失敗した場合にのみ、バインドされた $5041 = 71^2$ に到達します。 @prop:prec-nth-prime の証明が約束しているように、その素因数 $71$ は $7$ よりも大きくなります。
:::

## コードは原始的な帰納的です

第 1 章では、$\pi(m, n) = T(m + n) + n$ (@eq:rgm-pairing) によってペアをコーディングし、次のように有限シーケンスをコーディングしました。
$$ \operatorname{code}() = 0, \qquad \operatorname{code}(a_1, \dots, a_k) = 1 + \pi(a_1, \operatorname{code}(a_2, \dots, a_k)), $$
長さは $\operatorname{lh}(z)$、エントリは $\operatorname{entry}(z, i)$ (@thm:rgm-sequence-coding) です。第 1 章では、これらの関数が計算可能であることを証明しました。これらは原始的な帰納的でもあり、第 4 章と第 9 章で必要なものです。

::: proposition prop:prec-coding (Coding is primitive recursive) {lean="none: the proof needs the n-th prime as a primitive recursive function, which this library has not stated yet"}
$\pi$ のペア、そのコンポーネント $\pi_1$ および $\pi_2$、関数 $\operatorname{cons}(a, z) = 1 + \pi(a, z)$、各 $k \ge 1$ の関数 $(a_1, \dots, a_k) \mapsto \operatorname{code}(a_1, \dots, a_k)$、長さ $\operatorname{lh}$、およびエントリ $\operatorname{entry}$ は、基本的な帰納的です。
:::

::: proof
$T(d) = \operatorname{quot}(d(d + 1), 2)$、つまり $\pi$ は原始帰納的です。 $T(m + n) \ge m + n$ 以降、$m$ と $n$ は両方とも最大 $\pi(m, n)$ になります。それで
$$ \pi_1(z) = \mu m \le z \, [\, \exists n \le z \;\, \pi(m, n) = z \,], \qquad \pi_2(z) = \mu n \le z \, [\, \exists m \le z \;\, \pi(m, n) = z \,]. $$
この場合、$\operatorname{cons}$ は合成であり、$\operatorname{code}(a_1, \dots, a_k) = \operatorname{cons}(a_1, \operatorname{cons}(a_2, \dots \operatorname{cons}(a_k, 0) \dots))$ は $\operatorname{cons}$ の $k$ コピーの合成です。

デコードの場合は、$\operatorname{hd}(z) = \pi_1(z \mathbin{\dot -} 1)$ と $\operatorname{tl}(z) = \pi_2(z \mathbin{\dot -} 1)$ とします。 $z = \operatorname{code}(a_1, \dots, a_k)$ と $k \ge 1$ の場合、$z - 1 = \pi(a_1, \operatorname{code}(a_2, \dots, a_k))$、つまり $\operatorname{hd}(z) = a_1$ と $\operatorname{tl}(z) = \operatorname{code}(a_2, \dots, a_k)$。 $\operatorname{tl}^{(i)}$ を $\operatorname{tl}$ に $i$ 回適用したもの、つまり原始帰納 $t(z, 0) = z$、$t(z, i + 1) = \operatorname{tl}(t(z, i))$ とします。 $i < k$ の場合、$\operatorname{tl}^{(i)}(z)$ は空ではないシーケンス $(a_{i + 1}, \dots, a_k)$ のコードであり、少なくとも $1$ および $\operatorname{tl}^{(k)}(z) = 0$ です。 $\operatorname{cons}(a, w) > w$ 以降、コード $z$ は少なくとも $k$ になります。それで
$$ \operatorname{lh}(z) = \mu i \le z \, [\, \operatorname{tl}^{(i)}(z) = 0 \,], $$
$\operatorname{entry}(z, i)$ は、$1 \le i \le \operatorname{lh}(z)$ の場合は $\operatorname{hd}(\operatorname{tl}^{(i - 1)}(z))$、それ以外の場合は $0$、ケースごとの定義。
:::

F2 は算術式 (@def:inc-godel-number) に番号を付け、数値が式または導出をコード化するかどうかを有界ループによってチェックしました。そのコードは素数のべき乗の積であり、素数は第 1 章と同様に $p_1 = 2$ から数えられ、ここより 1 桁遅れます。 @thm:prec-closure、@prop:prec-nth-prime、および @prop:prec-coding では、そのような各チェックは基本的な再帰述語です。これはゲーデルがそれを用いた形式であり、第 9 章ではこれに戻ります。

::: check chk:prec-predicates
1. $\mu y \le 10 \, [\, y^2 > 30 \,]$ と $\mu y \le 4 \, [\, y^2 > 30 \,]$ を計算します。
2. @eq:prec-mu-sum を使用して、積の合計として $\mu y \le 3 \, [\, y \ge 2 \,]$ を計算します。
3. $z = \operatorname{code}(1, 0)$ の $\pi_1(7)$、$\pi_2(7)$、および $\operatorname{lh}(z)$ を計算します。
:::
