---
title: 真理の割り当て
---

これまでの数式は意味のない文字列でした。各変数に真理値を与えると意味が生まれます。次に、各式も、F1 の真理値表のように各部分の値から計算された真理値を取得します。この本では、真理値は、F1 の T と F の代わりに、真の場合は 1、偽の場合は 0 になります。数字があればルールは短くなります。

## 課題とその延長

::: definition def:plf-truth-assignment (真理の割り当て)
**真理の割り当て**は、命題変数のセットから $\{0, 1\}$ への関数 $v$ です。 $v$ のドメインに $\operatorname{var}(\varphi)$ が含まれる場合、$v$ は $\varphi$ の割り当てであると言います。
:::

::: lean def:plf-truth-assignment
:::

接続詞のルールは、$\{0, 1\}$ の関数として記述された、F1、第 1 章の真理値表です。
$$ \neg a = 1 - a, \quad a \wedge b = \min(a, b), \quad a \vee b = \max(a, b), \quad (a \to b) = \max(1 - a, b), \quad (a \leftrightarrow b) = \begin{cases} 1 & a = b \\ 0 & a \neq b. \end{cases} $$ {#eq:plf-truth-functions}
たとえば、$a \to b$ は、F1 のように、$a = 1$ および $b = 0$ の場合にのみ 0 になります。

::: theorem thm:plf-valuation-extension (任務の延長)
$v$ をすべての変数のセットに対する真理の割り当てとする。 $\{0, 1\}$ への数式からの関数 $\overline{v}$ は 1 つだけあり、@eq:plf-truth-functions の関数を持つ各変数 $p$、$\overline{v}(\bot) = 0$、$\overline{v}(\neg \psi) = 1 - \overline{v}(\psi)$、$\overline{v}((\psi \circ \chi)) = \overline{v}(\psi) \circ \overline{v}(\chi)$ の $\overline{v}(p) = v(p)$ になります。
:::

::: proof
これは、$X = \{0, 1\}$、$a(p) = v(p)$、$a(\bot) = 0$、$g_\neg(x) = 1 - x$、$g_\circ$ を備えた @thm:plf-recursion-formulas であり、@eq:plf-truth-functions の $\circ$ の機能です。
:::

::: lean thm:plf-valuation-extension
:::

数値 $\overline{v}(\varphi)$ は、$v$ の下の $\varphi$ の *値* です。 $\overline{v}(\varphi) = 1$ のとき、$v$ が $\varphi$ を満たすといいます。 @fig:plf-valuation-flow が示すように、値は葉から木に向かって流れます。

::: figure fig:plf-valuation-flow {fig=f2-plf-valuation-flow width=0.5}
$p = q = r = 1$ の下の $((p \wedge q) \to \neg r)$ のツリーのノードの値。値は葉から上に移動します。ルートは $1 \to 0 = 0$ を取得します。
:::

## 値は式の変数によって異なります

真理値の割り当てではすべての変数に値が与えられますが、$\varphi$ の値は $\varphi$ に出現する変数のみを使用します。真理値表にはそれらのみがリストされているのはこのためです。

::: proposition prop:plf-coincidence (偶然の一致)
$v$ と $w$ を、$\operatorname{var}(\varphi)$ に一致する真理の割り当てとする。続いて$\overline{v}(\varphi) = \overline{w}(\varphi)$。
:::

::: proof
$\varphi$ の帰納法により、すべての $v$ と $w$ の主張を一度に証明します。 $\varphi$ が変数 $p$ の場合、$p \in \operatorname{var}(\varphi)$、つまり $\overline{v}(p) = v(p) = w(p) = \overline{w}(p)$ になります。 $\varphi = \bot$ の場合、両方の値は 0 です。$\varphi = \neg \psi$ の場合、$\operatorname{var}(\psi) = \operatorname{var}(\varphi)$ となるため、$v$ と $w$ は $\operatorname{var}(\psi)$ で一致し、仮説 $\overline{v}(\psi) = \overline{w}(\psi)$ により一致します。だから$\overline{v}(\varphi) = 1 - \overline{v}(\psi) = \overline{w}(\varphi)$。 $\varphi = (\psi \circ \chi)$ の場合、$v$ と $w$ は、どちらも $\operatorname{var}(\varphi)$ のサブセットであるため、$\operatorname{var}(\psi)$ と $\operatorname{var}(\chi)$ について一致します。この仮説では、$\psi$ と $\chi$ に等しい値が与えられ、$\varphi$ にも同様の値が与えられます。
:::

::: lean prop:plf-coincidence
:::

したがって、ドメインが $\operatorname{var}(\varphi)$ を含むセットである割り当ての下で、$\varphi$ の値について話すことができます。何らかの方法ですべての変数に拡張します。 @prop:plf-coincidence では、値は選択に依存しません。

## 値とテーブルの計算

$\overline{v}$ の定義は再帰であり、その計算も再帰です。

::: algorithm alg:plf-eval (式の値)
1. $\varphi$ をそのツリーによって与えられる式とし、$v$ を $\varphi$ への代入とします。
2. $\varphi$ が変数 $p$ の場合: $v(p)$ を返します
3. $\varphi$ が $\bot$ の場合: 0 を返す
4. $\varphi$ が $\neg \psi$ の場合: $a$、$\psi$ の値を計算し、$1 - a$ を返します。
5. $\varphi$ が $(\psi \circ \chi)$ の場合: $\psi$ の値 $a$ と $\chi$ の $b$ を計算し、@eq:plf-truth-functions によって $a \circ b$ を返します。
:::

ツリーの各ノードは 1 回訪問されるため、時間は $\varphi$ の長さに比例します。以下は、examples/F2/formula パッケージのメソッド `Eval` です。タイプ `Assignment` は、変数の名前を 0 または 1 にマップします。

```go file=examples/F2/formula/eval.go region=eval
switch f.Kind {
case Var:
    return v[f.Name]
case Bot:
    return 0
case Not:
    return 1 - f.A.Eval(v)
}
a, b := f.A.Eval(v), f.B.Eval(v)
switch f.Kind {
case And:
    return min(a, b)
case Or:
    return max(a, b)
case Imp:
    return max(1-a, b)
}
if a == b { // Iff
    return 1
}
return 0
```

F1 の真理値表 (@alg:truth-table) は、$\operatorname{var}(\varphi)$ へのすべての割り当てに対する値 $\overline{v}(\varphi)$ のリストになります。

::: algorithm alg:plf-truth-table (数式の真理値表)
1. $p_1, \dots, p_n$ を、最初に出現した順に $\varphi$ の変数とします。
2. $r = 0, 1, \dots, 2^n - 1$用
3. | $i = 1, \dots, n$の場合：$n$ビットのうち左から数えて$r$のビット$i$が1の場合は$v(p_i) = 0$、0の場合は$v(p_i) = 1$とする
4. | @alg:plf-eval によって $\overline{v}(\varphi)$ を計算し、行 $v(p_1), \dots, v(p_n), \overline{v}(\varphi)$ を出力します。
:::

F1 のテーブルと同様に、最初の行では各変数に値 1 が与えられます。 Go パッケージのループは次のとおりです。

```go file=examples/F2/formula/eval.go region=table
for r := 0; r < 1<<n; r++ {
    v := Assignment{}
    row := make([]int, 0, n+1)
    for i, x := range vars {
        v[x] = 1 - (r>>(n-1-i))&1
        row = append(row, v[x])
    }
    t.Rows = append(t.Rows, append(row, f.Eval(v)))
}
```

テーブルには $2^n$ 行があり、各行には $\ell$ から $\varphi$ の長さで直線的に時間がかかるため、テーブル全体では $2^n \ell$ の時間かかります。 @sec:plf-counting はこのコストに戻ります。

::: example ex:plf-table (ツリーから読み取られたテーブル)
$\varphi = ((p \wedge q) \to \neg r)$ の場合、変数は $p$、$q$、および $r$ で、テーブルは @fig:plf-opening 内のテーブルです。 $p \wedge q$ が 1 で、$\neg r$ が 0 の場合、つまり $p = q = r = 1$ の場合、値は 0 になります。したがって、テーブルの最初の行には 0 があり、他の 7 行には 1 があります。
:::

::: check chk:plf-valuations
1. $v(p) = 1$、$v(q) = 0$、$v(r) = 0$とします。 $\varphi = ((p \to q) \to (\neg p \vee r))$ に対する $\overline{v}(\varphi)$ をノードごとに計算します。
2. $(p_1 \wedge p_2) \vee (p_3 \to p_1)$ の真理値表は何行ありますか?
3. $v(p) = 1$ と $w(p) = 0$ とし、両方とも $q$ に値 1 を与えます。 $\overline{v}(\varphi) \neq \overline{w}(\varphi)$ を含む式 $\varphi$ と、$p$ を含む $\overline{v}(\varphi) = \overline{w}(\varphi)$ を含む式を見つけます。
:::
