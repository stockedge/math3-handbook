---
title: 「機械は再帰的だ」
---

@thm:murec-recursive-computable の逆には、再帰関数を使用した登録プログラムの実行について話す方法が必要です。この方法は F2 のもので、ゲーデルは式と証明に番号を付けました。各構成に番号を付け、それぞれの実行に番号を付けました。この場合、「$s$ は、$x$ での $P_e$ の停止実行の番号です」は、$e$、$x$、および $s$ のプリミティブ再帰述語です。 run の値は、$s$ の原始帰納関数です。 $s$ を 1 回検索すると、実行が見つかります。

## 数値としての構成

$e$ をプログラム $P_e$ (@prop:rgm-numbering) の番号、$k \ge 1$ を入力の数とします。 $m(e, k)$ を $k$ と $P_e$ が指定する最大のレジスタのうち大きい方とします。 $m = m(e, k)$ を使用した @def:rgm-configuration の構成 $(\ell; r_0, \dots, r_m)$ は、コードを取得します。
$$ \ulcorner (\ell; r_0, \dots, r_m) \urcorner = \operatorname{code}(\ell, r_0, r_1, \dots, r_m) $$ {#eq:murec-config-code}
したがって、$\ell$ はコードのエントリ $1$ であり、$r_j$ はエントリ $j + 2$ です。 @fig:murec-coding は 1 つのコードを計算します。

::: figure fig:murec-coding {fig=f5-murec-coding width=1.0}
入力 $1, 0$ に対する第 1 章のプログラム追加の最初の構成 $(1; 0, 1, 0, 0)$ とそのコード。コードは右から $\operatorname{code}(0) = 1$、$\operatorname{code}(0, 0) = 1 + \pi(0, 1) = 3$、$\operatorname{code}(1, 0, 0) = 1 + \pi(1, 3) = 14$、$\operatorname{code}(0, 1, 0, 0) = 1 + \pi(0, 14) = 120$、$\operatorname{code}(1, 0, 1, 0, 0) = 1 + \pi(1, 120) = 7\,502$ のように構築されます。
:::

ステップは 1 つまたは 2 つのエントリ、つまり次の命令の番号 $\ell$ と、場合によっては 1 つのレジスタを変更します。コード化されたシーケンスの 1 つのエントリを変更することは、基本的な帰納的です。 $\operatorname{set}(z, i, a)$ を、$1 \le i \le \operatorname{lh}(z)$ の場合、$i$ 番目のエントリを $a$ に置き換えたシーケンス $z$ のコードとします。

::: lemma lem:murec-set (Changing an entry) {lean="none: the proof needs the prime power coding of configurations, which this library has not stated yet"}
関数 $\operatorname{set}$ は基本的な再帰関数です。
:::

::: proof
各引数で $\pi$ が増加しているため、コード $\operatorname{code}(a_1, \dots, a_n) = 1 + \pi(a_1, \operatorname{code}(a_2, \dots, a_n))$ は、$n$ の帰納法により各エントリで増加しています。 $z$ の各エントリは、$\pi(a, w) \ge a$ 以降、最大 $z$ です。したがって、$\operatorname{set}(z, i, a)$ のすべてのエントリは最大でも $v = \max(z, a)$ であり、$\operatorname{set}(z, i, a)$ は最大でも $v$ の $n = \operatorname{lh}(z)$ コピーのコード $\operatorname{rep}(v, n)$ です。関数 $\operatorname{rep}$ は、基本再帰 $\operatorname{rep}(v, 0) = 0$、$\operatorname{rep}(v, n + 1) = \operatorname{cons}(v, \operatorname{rep}(v, n))$ です。それから
$$ \operatorname{set}(z, i, a) = \mu w \le \operatorname{rep}(v, n) \, [\, \operatorname{lh}(w) = n \wedge \operatorname{entry}(w, i) = a \wedge \forall j \le n \, (j \ne i \rightarrow \operatorname{entry}(w, j) = \operatorname{entry}(z, j)) \,], $$
プリミティブ再帰述語の有界最小化 (@thm:prec-closure、@prop:prec-coding)。正確に 1 つのシーケンスにこれらのエントリがあり、そのコードが境界を下回っているため、検索によってコードが見つかります。
:::

::: theorem thm:murec-step-primitive (A step is primitive recursive) {lean="none: the proof needs the prime power coding of configurations, which this library has not stated yet"}
各 $k \ge 1$ には、基本的な再帰関数 $\operatorname{init}_k(e, x)$ および $\operatorname{step}(e, c)$ と、すべてのプログラム $P_e$ および入力 $x \in \mathbb{N}^k$ に対して次のような基本的な再帰述語 $\operatorname{Halt}(e, c)$ があります。

1. $\operatorname{init}_k(e, x)$ は、$x$ での $P_e$ の実行の最初の構成 $(1; 0, x_1, \dots, x_k, 0, \dots, 0)$ のコードです。
2. $c$ が構成のコードである場合、$\operatorname{Halt}(e, c)$ はその構成が停止しているときに正確に保持され、そうでない場合は、$\operatorname{step}(e, c)$ が次の構成のコードになります。
:::

::: proof
命令には @prop:rgm-numbering のように番号が付けられます。$\mathrm{halt}$ は $0$、$\mathrm{inc}(r)$ は $2r + 1$、$\mathrm{dec}(r, j)$ は $2\pi(r, j) + 2$、$e$ は命令の番号のリストのコードです。したがって、$\ell$ 番目の命令の番号は $a = \operatorname{entry}(e, \ell)$ で、そのレジスタは、奇数 $a$ の場合は $\operatorname{reg}(a) = \operatorname{quot}(a \mathbin{\dot -} 1, 2)$、偶数 $a \ge 2$ の場合は $\pi_1(\operatorname{quot}(a \mathbin{\dot -} 2, 2))$ ($\operatorname{reg}(0) = 0$ 付き)、$\mathrm{dec}$ のターゲットは $\pi_2(\operatorname{quot}(a \mathbin{\dot -} 2, 2))$ です。これらは、原始的な再帰関数からのケース別の定義です。

1. $P_e$ が指定する最大のレジスタは、$1 \le i \le \operatorname{lh}(e)$ に対する $\operatorname{reg}(\operatorname{entry}(e, i))$ の有界最大値であり、これは境界上のプリミティブな再帰です。したがって、$m(e, k)$ は原始帰納的であり、
$$ \operatorname{init}_k(e, x) = \operatorname{cons}(1, \operatorname{cons}(0, \operatorname{cons}(x_1, \dots \operatorname{cons}(x_k, \operatorname{rep}(0, m(e, k) \mathbin{\dot -} k)) \dots))) $$
@lem:murec-setの証明から$\operatorname{rep}$と。
2. $\ell = \operatorname{entry}(c, 1)$ と $a = \operatorname{entry}(e, \ell)$ とします。 $\ell = 0$、$\ell > \operatorname{lh}(e)$、または $a = 0$ の場合、構成は停止しています。それが$\operatorname{Halt}(e, c)$です。 $r = \operatorname{reg}(a)$ と $v = \operatorname{entry}(c, r + 2)$、$R_r$ の内容とします。 $\operatorname{step}(e, c)$ をケース別に定義します。
- $\operatorname{Halt}(e, c)$の場合: $c$;
- $a$ が奇数の場合: $\operatorname{set}(\operatorname{set}(c, r + 2, v + 1), 1, \ell + 1)$;
- $a$ が偶数で、$v > 0$ の場合: $\operatorname{set}(\operatorname{set}(c, r + 2, v \mathbin{\dot -} 1), 1, \ell + 1)$;
- $a$ が偶数で、$v = 0$: $\operatorname{set}(c, 1, \pi_2(\operatorname{quot}(a \mathbin{\dot -} 2, 2)))$ の場合。

@def:rgm-program の 3 つのケースです。レジスタ $r$ は $P_e$ によって名前が付けられているため、$r \le m(e, k)$ および $r + 2 \le \operatorname{lh}(c)$ となります。関数は基本的な再帰関数と場合別の定義を組み合わせたものであるため、@thm:prec-closure および @lem:murec-set によって基本的な帰納的になります。
:::

## クLeanの述語

停止中の実行 $c_0, c_1, \dots, c_t$ は構成の有限シーケンスであるため、コードも持ちます。つまり、その構成のコードのシーケンスのコードです。

::: definition def:murec-t-predicate (Kleene's T predicate) {lean="none: the definition uses the coding of runs of register machines, which this library has not stated yet"}
$k \ge 1$ の場合、**Kleene の T 述語** $T_k(e, x, s)$、$e, s \in \mathbb{N}$ および $x \in \mathbb{N}^k$ の場合、次の場合に成立します。
$$ s = \operatorname{code}(\ulcorner c_0 \urcorner, \ulcorner c_1 \urcorner, \dots, \ulcorner c_t \urcorner), $$
ここで、$c_0, c_1, \dots, c_t$ は $x$ 上での $P_e$ の実行であり、$c_t$ はその最初の停止構成です。 *出力関数*は $U(s) = \operatorname{entry}(\operatorname{entry}(s, \operatorname{lh}(s)), 2)$ で、$s$ でコーディングされた最後の構成の $R_0$ の内容です。
:::

したがって、$T_k(e, x, s)$ は、「$s$ は、$x$ での $P_e$ の計算であり、停止します」と言います。実行はプログラムと入力によって決定されるため、$e$ および $x$ ごとに、そのような $s$ は最大 1 つあります。まさに実行が停止したときに 1 つあります。 $T_1$の場合は$T$と書きます。

::: algorithm alg:murec-t-predicate (計算を確認する)
入力: $e$、$x \in \mathbb{N}^k$、$s$。出力: $T_k(e, x, s)$ かどうか。

1. $s$ を $z_1, \dots, z_n$ にデコードします。 $n = 0$の場合、falseを返します
2. $z_1 \ne \operatorname{init}_k(e, x)$の場合、falseを返します
3. $i = 1, \dots, n$ の場合: $\operatorname{Halt}(e, z_i)$ の場合、$i = n$ かどうかを返します。 $i < n$ および $z_{i + 1} \ne \operatorname{step}(e, z_i)$ の場合、false を返します
4. falseを返す
:::

パッケージの関数 `T` は、ステップを計算するためにデコードされた構成を使用して、大きな整数に対してこれを実行します。

```go file=examples/F5/mu/kleene.go region=kleene
// History returns the code s of the computation of the program P_e on x:
// the code of the sequence of the codes of c_0, c_1, ..., c_t, where c_t is
// the first halting configuration. It returns false when the run does not
// halt within limit steps.
func History(e *big.Int, limit int, x ...int) (*big.Int, bool) {
    p := ProgramOf(e)
    tr := regm.Trace(p, limit, x...)
    if !p.Halted(tr[len(tr)-1]) {
        return nil, false
    }
    codes := make([]*big.Int, len(tr))
    for i, c := range tr {
        codes[i] = ConfigCode(c)
    }
    return SeqCode(codes...), true
}

// T is Kleene's predicate: s is the code of a halting computation of P_e
// on the input x. It checks the first configuration, each step, and that
// the last configuration halts and is the only one that does.
func T(e *big.Int, x []int, s *big.Int) bool {
    p := ProgramOf(e)
    cs := SeqDecode(s)
    if len(cs) == 0 {
        return false
    }
    want := ConfigCode(regm.Start(p, x...))
    for i, z := range cs {
        if z.Cmp(want) != 0 {
            return false
        }
        c, _ := ConfigOf(z)
        if p.Halted(c) {
            return i == len(cs)-1
        }
        p.Step(&c)
        want = ConfigCode(c)
    }
    return false
}

// U is the output of a computation: R0 in its last configuration.
func U(s *big.Int) int {
    cs := SeqDecode(s)
    c, _ := ConfigOf(cs[len(cs)-1])
    return c.Reg(0)
}
```

@fig:murec-t-predicate は、$1, 0$ での Add の実行とそのコードを示します。構成のコードは 4 桁で、実行のコード $s$ は $210$ になります。各ペアのサイズはおよそ数値の 2 乗に等しいため、$t$ ステップの実行のコードは、1 つの構成のコードの約 $2^t$ 倍の桁数になります。テスト `TestKleene` は、最大 9 つの構成を持つ $x + y \le 2$ を使用した追加の実行で $T$ をチェックし、$T$ が $s \pm 1$、$s \pm 2$、および $s \pm 3$ で失敗することをチェックします。

::: figure fig:murec-t-predicate {fig=f5-murec-t-predicate width=1.0}
入力 $1, 0$ での Add の実行: コード $7\,502$、$2\,413$、$3\,318$、$3\,159$、$3\,399$、および $3\,648$ を使用した、$(1; 0, 1, 0, 0)$ から停止中の $(7; 1, 0, 0, 0)$ までの 6 つの構成。ランのコード $s$ は、これら 6 つの数字のコードであり、$210$ 桁の数字です。 $T_2(e, (1, 0), s)$ は最初のコードを $\operatorname{init}_2$ と照合し、各矢印を $\operatorname{step}$ と照合して、最後の構成のみが停止することを確認します。 $U(s) = 1$ は、最後のコードの $R_0$ を読み取ります。
:::

::: theorem thm:murec-normal-form (Kleene normal form) {lean="none: the proof needs Kleene's T predicate, which this library has not stated yet"}
各 $k \ge 1$ について、述語 $T_k$ と関数 $U$ は基本帰納的であり、すべての $e$ およびすべての $x \in \mathbb{N}^k$ について
$$ \varphi^{(k)}_e(x) \simeq U(\mu s \, [\, T_k(e, x, s) \,]). $$ {#eq:murec-normal-form}
特に、すべての計算可能な関数は部分帰納的です。
:::

::: proof
$T_k(e, x, s)$ は以下と同等です
$$ \operatorname{lh}(s) \ge 1 \wedge \operatorname{entry}(s, 1) = \operatorname{init}_k(e, x) \wedge \operatorname{Halt}(e, \operatorname{entry}(s, \operatorname{lh}(s))) \wedge \forall i < \operatorname{lh}(s) \, \bigl( i \ge 1 \rightarrow \neg \operatorname{Halt}(e, \operatorname{entry}(s, i)) \wedge \operatorname{entry}(s, i + 1) = \operatorname{step}(e, \operatorname{entry}(s, i)) \bigr). $$
実際、条件は、$s$ のエントリが、@thm:murec-step-primitive を使用した $i$ の誘導により、最初の停止構成までの $c_0, c_1, \dots$ のコードであることを示しています。量化子は $\operatorname{lh}(s)$ によって制限されるため、$T_k$ は @thm:prec-closure と @prop:prec-coding によるプリミティブ再帰であり、$U$ は $\operatorname{entry}$ と $\operatorname{lh}$ の合成です。

検索内の関数 $\overline{\operatorname{sg}}(\chi_{T_k}(e, x, s))$ は完全です。 $x$ での $P_e$ の実行が停止した場合、ちょうど 1 つの $s$ が $T_k(e, x, s)$ を満たすため、検索でそれが見つかり、実行終了時の $U(s)$ は $R_0$ の内容 ($\varphi^{(k)}_e(x)$) になります。実行が停止せず、$T_k$ を満たす $s$ がなく、検索が停止しない場合、@eq:murec-normal-form の両側は未定義になります。

一部の $e$ では、計算可能な $f \colon \mathbb{N}^k \rightharpoonup \mathbb{N}$ は $\varphi^{(k)}_e$ になります。 $e$を修正してください。次に、@eq:murec-normal-form の右側は 1 つの最小化を伴う原始帰納関数の合成であるため、$f$ は部分帰納的です。
:::

@eq:murec-normal-form の右側は、$\varphi^{(k)}_e$ の **クLean正規形** です。検索は、基本再帰関数と部分再帰関数の間のすべての違いです。 @fig:murec-normal-form が形状を描画します。検索は計算方法としては絶望的です。$1, 0$ での Add の実行を見つけるには、$210$ 桁の数値より下のすべての数値をテストすることになります。定理は何を定義できるかに関するものであり、速度に関するものではありません。

::: figure fig:murec-normal-form {fig=f5-murec-normal-form width=1.0}
パイプラインとしての通常の形式は $U(\mu s \, [\, T_k(e, x, s) \,])$ です。検索は、固定 $e$ および $x$ を含む $s = 0, 1, 2, \dots$ を基本的な再帰テスト $T_k$ にフィードします。最初に渡された $s$ で停止し、それをプリミティブ再帰 $U$ に渡し、値を読み取ります。 $T_k$ の周りのループを除くすべては、基本的な帰納的です。
:::

::: proposition prop:murec-one-mu (検索は 1 回で十分です)
すべての部分再帰関数 $f \colon \mathbb{N}^k \rightharpoonup \mathbb{N}$ は、$\operatorname{Mu}$ が 1 つだけある項で表されます。プリミティブ再帰関数 $g$ および $u$ と $f(x) \simeq u(\mu s \, [\, g(x, s) = 0 \,])$ があります。 $f$ が合計の場合、検索は $x$ ごとに停止します。
:::

::: proof
@thm:murec-recursive-computable、一部の $e$ については $f = \varphi^{(k)}_e$ による。 @thm:murec-normal-form、$f(x) \simeq U(\mu s \, [\, T_k(e, x, s) \,])$ による。 $g(x, s) = \overline{\operatorname{sg}}(\chi_{T_k}(e, x, s))$ と $u = U$ を例に挙げます。どちらも原始的な帰納的であり、それらの用語には $\operatorname{Mu}$ はありません。 $f$ が合計の場合、実行は $x$ ごとに停止し、検索が停止します。
:::

::: lean prop:murec-one-mu
:::

用語は、相互に入れ子になったり、再帰内で多数の検索を使用したりすることがあります。 @prop:murec-one-mu は、用語をプログラムにコンパイルして実行を検索するという代償を払って、それらすべてを外部で 1 回の検索と交換できると述べています。

ユニバーサル機能はさらなる結果です。関数 $(e, x) \mapsto \varphi^{(k)}_e(x)$ は、$e$ が変数になった $U(\mu s \, [\, T_k(e, x, s) \,])$ であり、$k + 1$ 引数の部分再帰関数です。したがって、プログラムによって計算されます。第 6 章では、このプログラムをユニバーサル プログラムとして書き出します。

::: check chk:murec-from-machines
1. 構成 $(2; 0, 0, 0, 0)$ のコードを計算し、@fig:murec-t-predicate と照合します。
2. @fig:murec-t-predicate の 3 番目から 4 番目の構成までのステップは、Add のどの命令で行われ、@thm:murec-step-primitive の証明のどの場合ですか?
3. @eq:murec-normal-form の検索で未定義の値が見つからないのはなぜですか?
:::
