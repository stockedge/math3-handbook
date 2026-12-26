---
title: 代用
---

「各 $x$ はプロパティ $\varphi$ を持っています」から、$t$ という用語で名付けられたオブジェクトがそれを持っていると推測できます。このルールを述べるには、$\varphi$ の $x$ の代わりに $t$ を置く必要があります。第 1 章では命題変数の式を置き換えましたが、何も問題はありませんでした (@def:plf-substitution)。ここで問題が発生する可能性があります。$t$ の変数が量化子のスコープに入り、その意味が変わる可能性があります。このセクションでは、置換を定義し、意味を維持する条件を見つけ、第 6 章のルールの基礎となる置換補題を証明します。

## 用語の置き換え

::: definition def:fol-term-substitution (用語の置き換え)
$t$ を項、$x$ を変数とします。用語 $u$ の場合、用語 $u[t/x]$ は、$x$ の各出現箇所が $t$ に置き換えられた $u$ になります。式 $\varphi$ の場合、式 $\varphi[t/x]$ は $\varphi$ の再帰によって定義されます。

1. 原子式の場合、各項の $x$ を $t$ に置き換えて、$R(u_1, \dots, u_n)[t/x] = R(u_1[t/x], \dots, u_n[t/x])$、$(u_1 = u_2)[t/x] = (u_1[t/x] = u_2[t/x])$、および $\bot[t/x] = \bot$ とします。
2. $(\neg \psi)[t/x] = \neg \psi[t/x]$ および $(\psi \circ \chi)[t/x] = (\psi[t/x] \circ \chi[t/x])$;
3. $y = x$ の場合は $(\forall y \, \psi)[t/x] = \forall y \, \psi$、$y \neq x$ の場合は $(\forall y \, \psi)[t/x] = \forall y \, \psi[t/x]$。 $\exists$も同様です。

この操作は、$x$ の $t$ の**置換**です。
:::

したがって、$\varphi[t/x]$ は、$x$ の自由な出現を正確に置き換えます。句 3 は、$x$ の量化子で停止します。 $x \notin \operatorname{FV}(\varphi)$ の場合は、$\varphi$ の帰納法により $\varphi[t/x] = \varphi$ になります。式に $\varphi(x)$ と書くときは、F1 のように、$\varphi[t/x]$ に対して $\varphi(t)$ と書きます。述語 $P(x)$ がステートメント $P(a)$ を与えます。

たとえば、$\varphi$ を $\exists y \, (x < y)$ とすると、順序的には $x$ が最大の要素ではないことがわかります。次に、$\varphi[S(z)/x]$ は $\exists y \, (S(z) < y)$ であり、予想どおり $S(z)$ が最大の要素ではないことがわかります。しかし、$\varphi[y/x]$ は $\exists y \, (y < y)$ であり、これは別のことを示しています。つまり、ある要素がそれ自体の下にあるということです。新しい $y$ は、量化子 $\exists y$ によって *キャプチャ*されました。 @fig:fol-capture は 2 つのケースを示しています。

::: figure fig:fol-capture {fig=f2-fol-capture width=0.95}
捕獲。左: $\exists y \, (x < y)$ では、自由な $x$ は $y$ という用語に置き換えられ、新しい $y$ はそれをバインドする数量子 $\exists y$ に分類されます。結果 $\exists y \, (y < y)$ は、それぞれの厳密な順序で false になります。右: まずバインドされた $y$ の名前を新しい変数 $z$ に変更し、次に置換します。結果 $\exists z \, (y < z)$ は、意図したとおり、$y$ が最大の要素ではないことを示します。
:::

## 代替可能な用語

::: definition def:fol-substitutable (代替可能な用語)
これが成立する場合、$\varphi$ での再帰により、用語 $t$ は $\varphi$ の $x$ の**置換可能**です。

1. $\varphi$ はアトミックです。または
2. $\varphi$ は $\neg \psi$ または $(\psi \circ \chi)$ であり、$t$ は $\psi$ および $\chi$ の $x$ の代わりに使用できます。または
3. $\varphi$ は $\forall y \, \psi$ または $\exists y \, \psi$ であり、$x \notin \operatorname{FV}(\varphi)$ または $y \notin \operatorname{var}(t)$ のいずれかで、$\psi$ の $x$ は $t$ に置き換えられます。
:::

つまり、$t$ は、$\varphi$ の $x$ の自由な出現が量化子 $\forall y$ または $\exists y$ ($y$ が $t$ の変数) の範囲内にない場合、$\varphi$ の $x$ の代わりに使用できます。 2 つのケースは常に安全です。閉項は各式の各変数に代入可能であるため、$\varphi$ には出現しない変数です。第 3 条により、$y$ という用語は、$\exists y \, (x < y)$ の $x$ の代わりに使用できません。

まず項に関する補題が必要です。 $u[t/x]$ の値は、$t$ の値に $x$ を加えた $u$ の値です。

::: lemma lem:fol-term-substitution (用語の置き換え)
各構造 $\mathfrak{A}$、代入 $s$、項 $u$ および $t$ について:
$$
(u[t/x])^{\mathfrak{A}}[s] = u^{\mathfrak{A}}[s(x \mid t^{\mathfrak{A}}[s])] 。
$$
:::

::: proof
$b = t^{\mathfrak{A}}[s]$ とし、$u$ で誘導を使用します。 $u = x$の場合、両側は$b$になります。 $u$ が別の変数 $y$ の場合、両側は $s(y)$ になります。 $u$ が定数シンボル $c$ の場合、両側は $c^{\mathfrak{A}}$ になります。 $u = f(u_1, \dots, u_n)$ の場合は $u[t/x] = f(u_1[t/x], \dots, u_n[t/x])$ であり、この主張は各 $u_i$ と @prop:fol-term-value の条項 3 の帰納仮説から導き出されます。
:::

::: lean lem:fol-term-substitution
:::

::: theorem thm:fol-substitution (置換補題)
$\varphi$ の $x$ を $t$ に置き換えることができます。各構造 $\mathfrak{A}$ および各割り当て $s$ について、
$$
\mathfrak{A} \models \varphi[t/x][s] \quad \text{if and Only if} \quad \mathfrak{A} \models \varphi[s(x \mid t^{\mathfrak{A}}[s])] 。
$$
:::

::: proof
$\varphi$ の帰納法により、すべての割り当てが一度に $s$ になります。 $b_s = t^{\mathfrak{A}}[s]$と書きます。

$\varphi$ がアトミックの場合、たとえば $R(u_1, \dots, u_n)$、その後 $\varphi[t/x] = R(u_1[t/x], \dots, u_n[t/x])$ となります。 @lem:fol-term-substitution により、$s$ の下の $u_i[t/x]$ の値は、各 $i$ の $s(x \mid b_s)$ の下の $u_i$ の値になります。したがって、どちらの側も同じタプルが $R^{\mathfrak{A}}$ にあると言います。式 $u_1 = u_2$ と $\bot$ は似ています。 $\neg \psi$ および $(\psi \circ \chi)$ の場合、$t$ という用語は、$\psi$ および $\chi$ の $x$ の代わりに使用でき、この主張は帰納仮説に基づいています。

$\varphi = \forall y \, \psi$ にしましょう。 2つのケースがあります。

ケース 1: $x \notin \operatorname{FV}(\varphi)$。続いて$\varphi[t/x] = \varphi$。割り当て $s$ と $s(x \mid b_s)$ は $\operatorname{FV}(\varphi)$ で一致するため、@thm:fol-coincidence までに両方が一緒に保持または失敗します。

ケース 2: $x \in \operatorname{FV}(\varphi)$。次に、$y \neq x$、そして $t$ は置換可能であるため、$\psi$ の $x$ は $y \notin \operatorname{var}(t)$ と $t$ で置換可能です。今度は $\varphi[t/x] = \forall y \, \psi[t/x]$、そして各 $a \in A$ について:

- $y \notin \operatorname{var}(t)$ なので、割り当て $s(y \mid a)$ と $s$ は $\operatorname{var}(t)$ に一致するため、項の一致補題により $b_{s(y \mid a)} = b_s$ になります。
- $x \neq y$、$s(y \mid a)(x \mid b_s) = s(x \mid b_s)(y \mid a)$以降。

したがって、$\mathfrak{A} \models \varphi[t/x][s]$ は、それぞれの $a$、$\mathfrak{A} \models \psi[t/x][s(y \mid a)]$ の場合に成立します。帰納仮説により、これは $\mathfrak{A} \models \psi[s(y \mid a)(x \mid b_{s(y \mid a)})]$ を意味し、2 つの事実により、各 $a$ について $\mathfrak{A} \models \psi[s(x \mid b_s)(y \mid a)]$ を意味します。それが$\mathfrak{A} \models \forall y \, \psi[s(x \mid b_s)]$です。 $\exists y \, \psi$の場合も「一部の$a$用」と同様です。
:::

::: lean thm:fol-substitution
:::

証明では 1 か所で仮説が使用されます。$b_{s(y \mid a)} = b_s$ には $y \notin \operatorname{var}(t)$ が必要です。キャプチャ例では$t = y$、$t$の値が$a$と変化してしまい、まさに失敗です。

::: corollary cor:fol-instance (インスタンス)
$t$ が $\varphi$ の $x$ の代わりに使用できる場合、$\forall x \, \varphi \to \varphi[t/x]$ および $\varphi[t/x] \to \exists x \, \varphi$ が有効です。
:::

::: proof
$\mathfrak{A} \models \forall x \, \varphi[s]$ にしましょう。次に、各 $a$、特に $a = t^{\mathfrak{A}}[s]$ の $\mathfrak{A} \models \varphi[s(x \mid a)]$。 @thm:fol-substitutionとは、$\mathfrak{A} \models \varphi[t/x][s]$です。 2 番目の式では、$\mathfrak{A} \models \varphi[t/x][s]$ の場合は $\mathfrak{A} \models \varphi[s(x \mid t^{\mathfrak{A}}[s])]$ となるため、$t^{\mathfrak{A}}[s]$ は $\exists x \, \varphi$ の証人になります。
:::

したがって、$\forall x \, R(x) \to R(c)$ は有効です。仮説がなければ、当然の帰結は失敗します。$\forall x \, \exists y \, (x < y) \to \exists y \, (y < y)$ ($\varphi = \exists y \, (x < y)$ の場合 $t = y$) は、$(\mathbb{N}, <)$ に真の前提と誤った結論を持ちます。

## バインドされた変数の名前変更

数式の意味は、バインドされた変数の名前には依存しません。 $t$ が置換できない場合に、$x$ を $t$ に置換するには、まず名前を変更します。

::: proposition prop:fol-renaming (バインドされた変数の名前を変更する)
$y$ を $\varphi$ には出現しない変数とする。この場合、$\forall x \, \varphi$ は $\forall y \, \varphi[y/x]$ と論理的に同等であり、$\exists x \, \varphi$ は論理的に $\exists y \, \varphi[y/x]$ と同等です。
:::

::: proof
変数 $y$ は $\varphi$ には出現しないため、$\varphi$ の量化子は $y$ にバインドされず、$y$ は $\varphi$ の $x$ の代わりに使用できます。各 $a$ について、置換補題は $\mathfrak{A} \models \varphi[s(y \mid a)(x \mid a)]$ の場合に限り、$\mathfrak{A} \models \varphi[y/x][s(y \mid a)]$ を与えます。 $y \notin \operatorname{FV}(\varphi)$ 以降、割り当て $s(y \mid a)(x \mid a)$ と $s(x \mid a)$ は $\operatorname{FV}(\varphi)$ に一致します。したがって、@thm:fol-coincidence により、$\mathfrak{A} \models \varphi[s(x \mid a)]$ のときに $\mathfrak{A} \models \varphi[y/x][s(y \mid a)]$ が正確に成立します。 「各$a$用」または「一部の$a$用」を両側に取ります。
:::

数式の一部が同等の部分に置き換えられると論理的等価性が保たれるため、名前の変更は数式内でも機能します。

::: lemma lem:fol-replacement (交換)
$\psi$ と $\psi'$ を論理的に同等とし、$\varphi'$ を $\varphi$ 内の部分式 $\psi$ の 1 つの出現を $\psi'$ に置き換えた結果であるとします。したがって、$\varphi$ と $\varphi'$ は論理的に同等です。
:::

::: proof
@prop:plf-replacement と同様に、$\varphi$ での帰納法により。発生が $\varphi$ 自体である場合、その主張は仮説です。それ以外の場合、出現は $\varphi$ の一部にあり、帰納仮説は、その部分とその置換が同じ構造と割り当てによって満たされることを示します。次に、外部接続詞または量詞の @def:fol-satisfaction 節により、$\varphi$ および $\varphi'$ も同様です。数量詞の場合、仮説は各代入 $s(x \mid a)$ で使用されます。これが、論理的等価性が文だけでなくすべての代入で定義される理由です。
:::

@prop:fol-renaming および @lem:fol-replacement では、各式は論理的には、変数が自由でバインドされていない式と同等であり、各量化子が異なる変数をバインドします。また、特定の項 $t$ について、$t$ で発生する $\varphi$ の各バインド変数の名前を新しい変数に変更できます。結果では、各変数に $t$ が代入可能です。

## プログラムによる置き換え

プログラムは 1 回のパスで置換と名前変更を行います。スコープに空き $x$ がある量化子 $\forall y$ または $\exists y$ で、$y$ が $t$ の変数であるかどうかをチェックします。その場合、処理を続行する前に、$y$ の名前を新しい変数 $z$ に変更します。

::: algorithm alg:fol-substitute (名前変更による置換)
入力: 式 $\varphi$、変数 $x$、項 $t$。出力: $t$ の変数をキャプチャする各バインド変数の名前変更後に計算された式 $\varphi[t/x]$。

1. $\varphi$ がアトミックの場合、用語内の $x$ を $t$ に置き換えます。
2. $\varphi$ が $\neg \psi$ または $(\psi \circ \chi)$ の場合、$\psi$ と $\chi$ に置き換えます
3. $\varphi$ が量化子 $Q$ の $Q y \, \psi$、および $y = x$ または $x \notin \operatorname{FV}(\psi)$ の場合、$\varphi$ を返します。
4. $y \in \operatorname{var}(t)$ の場合、$\operatorname{var}(t)$、$\psi$、および $x$ にない変数 $z$ を選択します。 $\psi \gets \psi[z/y]$ と $y \gets z$ を設定します
5. $Q y \, \psi'$ を返します。ここで、$\psi'$ は、$\psi$、$x$、および $t$ のアルゴリズムの結果です。
:::

```go file=examples/F2/fol/subst.go region=subst
switch {
case f.Kind == Atom || f.Kind == Eq || f.Kind == Bot:
    return SubstNaive(f, x, t)
case f.Kind == Not:
    return Neg(Subst(f.A, x, t))
case f.Kind.IsBinary():
    return Binary(f.Kind, Subst(f.A, x, t), Subst(f.B, x, t))
}
y, body := f.Var, f.A // f is ∀y body or ∃y body
if y == x || !body.IsFree(x) {
    return f // no free occurrence of x: nothing to replace
}
if slices.Contains(t.Vars(), y) { // y would capture a variable of t
    z := Fresh(append(append(t.Vars(), body.Vars()...), x))
    body = Subst(body, y, V(z)) // rename the bound variable y to z
    y = z
}
return &Formula{Kind: f.Kind, Var: y, A: Subst(body, x, t)}
```

手順 4 では、$\psi$ では $z$ が発生しないため、$\psi[z/y]$ は @prop:fol-renaming と同様の名前変更になります。また、$z$ は $t$ の変数ではないため、新しい量化子は $t$ をキャプチャできません。 $\exists y \, (x < y)$ と $t = y$ では、関数 `Subst` は $\exists z \, (y < z)$ を返し、名前を変更しない単純な関数 `SubstNaive` は $\exists y \, (y < y)$ を返します。

::: check chk:fol-substitution
1. 定義に従って$(\forall x \, R(x, y) \wedge \exists y \, R(y, x))[f(x)/y]$を計算します。この式の $y$ を $f(x)$ に置き換えることはできますか?
2. $f(z)$ は $\forall y \, (R(x, y) \to \exists z \, R(z, x))$ の $x$ の代わりに使用できますか?
3. $\varphi$ の $x$ の代わりに $t$ が使用できるにもかかわらず、$\exists x \, \varphi \to \varphi[t/x]$ が無効となるような式 $\varphi$ と項 $t$ を見つけます。
:::
