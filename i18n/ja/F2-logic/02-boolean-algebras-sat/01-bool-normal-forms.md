---
title: 標準形
---

F1 では、真理値表から式を読み取ります。値 T (@exr:stmt-dnf) を持つ各行に 1 つの項が含まれます。このセクションでは、この方法が常に機能することを証明し、論理の法則で式を書き換える 2 番目の方法を示します。また、2 つの正規形のうち 1 つが式よりも指数関数的に長くなる可能性があることも示しています。

## リテラルと句

長い論理和 $\psi_1 \vee \psi_2 \vee \psi_3$ は $((\psi_1 \vee \psi_2) \vee \psi_3)$ を表し、同じことが $\wedge$ にも当てはまります。 @prop:stmt-laws の結合法則および交換法則により、値はグループ化やパーツの順序には依存しません。数式がない場合の論理和は $\bot$、数式がない場合の論理積は $\neg \bot$ となるため、以下の規則は $k = 0$ にも当てはまります。

::: definition def:bool-literal (リテラルと句)
**リテラル**は、変数 $p$ または変数の否定 $\neg p$ です。リテラル $p$ と $\neg p$ は相補的であり、$\ell$ を補うリテラルとして $\overline{\ell}$ と書きます。 **句**はリテラルの論理和 $\ell_1 \vee \dots \vee \ell_k$ です。 $k = 0$ を持つ句は空の句 $\bot$ です。
:::

::: lean def:bool-literal
:::

::: definition def:bool-cnf (接続正規形)
数式が句の結合 $C_1 \wedge \dots \wedge C_m$ である場合、式は **結合正規形**、つまり CNF になります。
:::

::: lean def:bool-cnf
:::

::: definition def:bool-dnf (選言正規形)
式は、各 $D_i$ がリテラルの結合である論理和 $D_1 \vee \dots \vee D_m$ の場合、**論理和正規形**、つまり DNF になります。
:::

::: lean def:bool-dnf
:::

たとえば、$(p \vee \neg q) \wedge \neg r$ は 2 つの句を持つ CNF にあり、$(p \wedge \neg q) \vee (\neg p \wedge q)$ は DNF にあります。 1 つのリテラルには両方の形式があります。

真理の割り当ては、少なくとも 1 つのリテラルに値 1 を与えると文節を満たし、各文節が満たされると CNF を満たします。したがって、文節内のリテラルの順序と繰り返しは重要ではなく、CNF の文節にも同じことが当てはまります。プログラムは、文節をリテラルのセットとして保存し、CNF を文節のセットとして保存します。このビューでは、空の句にはリテラルがなく、それを満たす代入もありません。また、句のない CNF は各代入によって満たされます。

## すべての式には両方の正規形があります

::: theorem thm:bool-normal-form (標準形)
各式 $\varphi$ は、DNF の式および CNF の式と論理的に同等であり、どちらも $\operatorname{var}(\varphi)$ の変数を持ちます。
:::

::: proof
$\operatorname{var}(\varphi) = \{p_1, \dots, p_n\}$ にしましょう。これらの変数の代入 $v$ を $\mu_v = \ell_1 \wedge \dots \wedge \ell_n$ とします。ここで、$v(p_i) = 1$ の場合は $\ell_i = p_i$、$v(p_i) = 0$ の場合は $\ell_i = \neg p_i$ となります。割り当て $w$ は、$w$ が $p_1, \dots, p_n$ 上の $v$ と一致するとき、正確に $\mu_v$ を満たします。 $\delta$ を、割り当て $v$ と $\overline{v}(\varphi) = 1$ に対する $\mu_v$ の論理和とします。次に、$w$ が $\varphi$ を満たす割り当てで $\operatorname{var}(\varphi)$ に同意したときに、$w$ は $\delta$ を満たします。これは、@prop:plf-coincidence までに、まさに $w$ が $\varphi$ を満たすときに発生します。したがって、$\delta$ は $\varphi$ と同等の DNF です。 $\varphi$ を満たす $v$ がない場合は、$\delta = \bot$。 $\varphi$ の変数を保持するには、代わりに $p_1 \wedge \neg p_1$ を使用します。

CNF の場合、最初の部分を $\neg \varphi$ に適用します。これにより、$\neg \varphi$ と同等の DNF $\mu_1 \vee \dots \vee \mu_m$ が得られます。この場合、$\varphi$ は $\neg(\mu_1 \vee \dots \vee \mu_m)$ と等価であり、ド モルガンの法則 (@prop:de-morgan-logic) および置換 (@prop:plf-replacement) により $\neg \mu_1 \wedge \dots \wedge \neg \mu_m$ となります。再びド・モルガンの法則によれば、$\neg \neg p$ は $p$ と同等であるため、$\neg(\ell_1 \wedge \dots \wedge \ell_n)$ は条項 $\overline{\ell_1} \vee \dots \vee \overline{\ell_n}$ と同等です。
:::

::: lean thm:bool-normal-form
:::

この証明では、F1 のようにテーブルから DNF を読み取ります。値 1 (@fig:bool-dnf-from-table) を持つ行ごとに 1 つの論理積です。 CNF には値 0 の行ごとに 1 つの句があり、その句はその行を除外します。

::: figure fig:bool-dnf-from-table {fig=f2-bool-dnf-from-table width=0.8}
3 つの変数の多数決関数のテーブル。少なくとも 2 つの変数が 1 の場合、値は 1 になります。値 1 の各行はリテラルの論理積を示し、4 つの論理積の論理積はテーブルの DNF になります。値 0 の各行は、CNF の 1 つの句を示します。
:::

## 書き換えによる正規形

テーブルには $2^n$ 行があるため、多くの変数を含む式の最初の証明は遅くなります。 2 番目の方法では、式を段階的に変更し、各ステップで部分式を同等の式に置き換えます。したがって、@prop:plf-replacement により、結果は $\varphi$ と同等になります。

::: algorithm alg:bool-cnf (書き換えによるCNF)
1. 各 $\psi \leftrightarrow \chi$ を $(\neg \psi \vee \chi) \wedge (\psi \vee \neg \chi)$ に置き換え、各 $\psi \to \chi$ を $\neg \psi \vee \chi$ に置き換えます。
2. $\neg$ が変数の前にのみ配置され、$\bot$ になるまで、$\neg(\psi \wedge \chi) \equiv \neg \psi \vee \neg \chi$、$\neg(\psi \vee \chi) \equiv \neg \psi \wedge \neg \chi$、$\neg \neg \psi \equiv \psi$ を使用して各 $\neg$ を内側に移動します。
3. $\neg \bot$ と $\bot$ を空の CNF と空の句に置き換えます。
4. 配布: $\wedge$ が $\vee$ 内になくなるまで、$\psi \vee (\chi_1 \wedge \chi_2)$ を $(\psi \vee \chi_1) \wedge (\psi \vee \chi_2)$ とミラー ケースに置き換えます。
:::

プログラム example/F2/sat は、1 回の再帰で 4 つのステップを実行します。関数 `cnf(f, pos, vs)` は、`pos` が true の場合は $f$ の CNF を返し、false の場合は $\neg f$ の CNF を返すため、ステップ 2 が途中で発生します。ステップ 4 は関数 `product` です。これは、2 つの CNF の論理和を 1 つの CNF に変換します。この CNF の句は、最初の句 $C$ と 2 番目の句 $D$ の結合 $C \cup D$ です。

```go file=examples/F2/sat/cnf.go region=cnf
switch f.Kind {
case formula.Var:
    return CNF{{vs.Lit(f.Name, !pos)}}
case formula.Bot:
    if pos {
        return CNF{{}} // the empty clause: value 0
    }
    return CNF{} // no clause: value 1
case formula.Not:
    return cnf(f.A, !pos, vs)
}
A := func(p bool) CNF { return cnf(f.A, p, vs) } // A(true) is a CNF of A, A(false) of ¬A
B := func(p bool) CNF { return cnf(f.B, p, vs) }
switch {
case f.Kind == formula.And && pos: // A ∧ B
    return append(A(true), B(true)...)
case f.Kind == formula.And: // ¬A ∨ ¬B
    return product(A(false), B(false))
case f.Kind == formula.Or && pos: // A ∨ B
    return product(A(true), B(true))
case f.Kind == formula.Or: // ¬A ∧ ¬B
    return append(A(false), B(false)...)
case f.Kind == formula.Imp && pos: // ¬A ∨ B
    return product(A(false), B(true))
case f.Kind == formula.Imp: // A ∧ ¬B
    return append(A(true), B(false)...)
case pos: // (¬A ∨ B) ∧ (A ∨ ¬B)
    return append(product(A(false), B(true)), product(A(true), B(false))...)
}
// ¬(A ↔ B) is (A ∨ B) ∧ (¬A ∨ ¬B)
return append(product(A(true), B(true)), product(A(false), B(false))...)
```

## 配布コスト

ステップ 4 ではサイズを増やすことができます。 $a$ 句を含む CNF と $b$ 句を含む CNF の積には、$ab$ 句があります。次の命題は、いくつかの式に対してこれより優れた方法は他にないことを示しています。

::: proposition prop:bool-cnf-blowup (CNF は飛躍的に長くなる可能性がある)
$\varphi_n = (p_1 \wedge q_1) \vee \dots \vee (p_n \wedge q_n)$、$2n$ リテラルを持つ DNF とします。 $\varphi_n$ に相当する各 CNF には、少なくとも $2^n$ 句があります。
:::

::: proof
$\psi$ を $\varphi_n$ と同等の CNF とします。 $x = (x_1, \dots, x_n)$ と $x_i \in \{p_i, q_i\}$ のそれぞれの選択肢について、$v_x$ が $x_1, \dots, x_n$ に 0 を与え、他の $n$ 変数に 1 を与えるようにします。次に、$v_x$ は各 $p_i \wedge q_i$ を false にするため、$\overline{v_x}(\psi) = 0$、および $\psi$ の一部の句 $C_x$ は、$v_x$ の下で値 0 になります。

$C_x$ には、各 $i$ のリテラル $x_i$ が含まれていると主張します。そうでない場合は、$w$ を $v_x$ とし、$x_i$ を 1 に変更します。その後、$w$ により $p_i \wedge q_i$ が真になり、$w$ は $\psi$ および $C_x$ を満たします。ただし、$w$ と $v_x$ の違いは $x_i$ のみであり、$C_x$ には $x_i$ (推定) も $\neg x_i$ ($v_x$ の下に値 1 があります) も含まれていません。したがって、$C_x$ は $w$ で同じ値 0 を持ち、矛盾します。また、$v_x$ では $C_x$ が false であるため、$C_x$ には $v_x(y) = 1$ を含むリテラル $y$ が含まれません。したがって、正のリテラルとして $C_x$ に出現する変数は、正確に $x_1, \dots, x_n$ になります。異なる選択肢 $x$ は異なる条項 $C_x$ を与え、$2^n$ の選択肢があります。
:::

`product` の方法では、$\varphi_n$ に対して正確に $2^n$ 句が与えられるため、境界は明確です。 @fig:bool-cnf-blowup は 2 つのサイズを比較します。 CNF は、@sec:bool-sat および @sec:bool-dpll の充足可能性アルゴリズムに必要な形式であり、@sec:bool-sat は、同等未満を要求した場合の爆発を回避する方法を示しています。

::: figure fig:bool-cnf-blowup {fig=f2-bool-cnf-blowup width=0.5}
最も短い CNF の節の数に対する $\varphi_n = (p_1 \wedge q_1) \vee \dots \vee (p_n \wedge q_n)$ のサイズ ($n$ の場合、対数スケールで 1 ～ 10)。式には $2n$ リテラルがあり、CNF には $2^n$ 句があります。
:::

::: check chk:bool-normal-forms
1. $p \wedge \neg q$、$(p \vee q) \wedge \neg r$、$\neg(p \vee q)$、$(p \wedge q) \vee r$ のどれが CNF にあり、どれが DNF にありますか?
2. $p \leftrightarrow q$ の DNF と CNF をテーブルから読み取ります。
3. 関数 `product` は、3 つの節を含む CNF と 4 つの節を含む CNF の論理和に何つの節を与えますか?
:::
