---
title: 代用
---

ルール β は、関数の引数をそのバインドされた変数に置きます。このセクションでは、すべての用語に対する操作 (置換) を定義します。

## キャプチャ

最初の引数を 2 番目の引数に適用する関数 $\lambda x.\lambda y.x y$ を取得し、それを変数 $y$ に適用します。結果は、引数に $y$ を適用する関数になります。本体 $\lambda y.x y$ の $x$ に対する $y$ のプレーン コピーは $\lambda y.y y$ を与え、その引数をそれ自体に適用します。引数内で解放されていた $y$ は、現在 $\lambda y$ によってバインドされています。これはキャプチャされています。本文のバインドされた $y$ はローカル名なので、最初に名前を $\lambda y.x y = \lambda y'.x y'$ に変更し、この用語にコピーすると $\lambda y'.y y'$ が正解になります。 @fig:ulc-capture は 3 つの木を示しています。 F2 は式 $\exists y\,(x < y)$ (@fig:fol-capture) に対して同じ問題に直面し、そのルールでは $t$ が $\varphi$ (@def:fol-substitutable) の $x$ に対して [[substitutable-term|substitutable]] である場合にのみ $\varphi[t/x]$ を使用します。関数の微積分は β のステップを拒否できないため、代わりに名前を変更します。

::: figure fig:ulc-capture {fig=f7-ulc-capture width=0.9}
$(\lambda x.\lambda y.x y)\,y \to {?}$ のステップでキャプチャします。左: $\lambda y.x y$ のボディ。$x$ の代わりに $y$ が配置されます。中央: プレーンなコピーは $\lambda y.y y$ を与え、新しい $y$ は $\lambda y$ によってバインドされます。右: $\lambda y$ の名前を $\lambda y'$ に変更すると、最初は $\lambda y'.y y'$ になり、$y$ は空きのままになります。
:::

## 定義

::: definition def:ulc-substitution (キャプチャを回避する置換)
$x$ を変数、$N$ を項とします。各用語 $M$ について、用語 $M[x := N]$ は、$M$ のサイズの再帰によって定義されます。

1. 各変数 $y \neq x$ の $x[x := N] = N$、および $y[x := N] = y$。
2. $(P Q)[x := N] = P[x := N]\; Q[x := N]$;
3. $y = x$ または $x \notin \operatorname{FV}(P)$ の場合は $(\lambda y.P)[x := N] = \lambda y.P$。
4. $y \neq x$、$x \in \operatorname{FV}(P)$、$y \notin \operatorname{FV}(N)$の場合は$(\lambda y.P)[x := N] = \lambda y.(P[x := N])$。
5. $y \neq x$、$x \in \operatorname{FV}(P)$、および $y \in \operatorname{FV}(N)$ の場合は $(\lambda y.P)[x := N] = \lambda z.(P[y := z][x := N])$。ここで、$z$ は、$x$ ではなく、$\operatorname{FV}(P) \cup \operatorname{FV}(N)$ にない $y', y'', y''', \dots$ の最初のものです。

この操作は **キャプチャ回避置換** です。
:::

::: lean def:ulc-substitution
:::

定義はカリーとフェイズ [@curry1958] に従います。句 3 は、$x$ をバインドする $\lambda$ で停止するため、@def:fol-term-substitution の句 3 と同様に、$x$ の空きオカレンスのみが置換されます。第 5 条は名前の変更です。節 5 では、変数が変数を置き換えるため、項 $P[y := z]$ のサイズは $P$ と同じになります。そのため、再帰はサイズが小さくなって終了します。新しい名前 $z$ は、$N$ では自由ではないため、$N$ の自由変数はキャプチャされません。また、$P$ では自由ではないため、$P$ の自由変数もキャプチャされません。 $z$ を別の選択すると、α と同等の結果が得られ、@sec:ulc-terms の規則に従って、$M$ のバインド変数は $\operatorname{FV}(N) \cup \{ x \}$ の外側で選択できるため、節 1 ～ 4 のみが必要になります。

パッケージの関数 `SubstNamed` は、句ごとにこの定義であり、句 5 の名前変更をログに記録します。

```go file=examples/F7/ulc/subst.go region=named
// SubstNamed is the substitution M[x := N] on named terms, after Curry. When
// M is λy.P and the λy would capture a free y of N, it first renames y to z,
// the first name of y with one, two, three, ... primes that is not x and is
// free in neither P nor N. The renamings are written to the log, when the log
// is not nil.
func SubstNamed(m *Named, x string, n *Named, log *[]string) *Named {
    switch m.Kind {
    case Var:
        if m.Name == x {
            return n
        }
        return m
    case App:
        return NApp(SubstNamed(m.Fun, x, n, log), SubstNamed(m.Arg, x, n, log))
    }
    y := m.Name
    if y == x || !contains(FreeNames(m), x) {
        return m // x is not free in m, so nothing changes
    }
    if !contains(FreeNames(n), y) {
        return NLam(y, SubstNamed(m.Body, x, n, log))
    }
    z := y + "'"
    for contains(FreeNames(m.Body), z) || contains(FreeNames(n), z) || z == x {
        z += "'"
    }
    if log != nil {
        *log = append(*log, fmt.Sprintf("rename λ%s to λ%s", y, z))
    }
    body := SubstNamed(m.Body, y, NVar(z), log)
    return NLam(z, SubstNamed(body, x, n, log))
}

```

`ExampleSubstNamed` は、5 つの置換をそれぞれ名前変更のリストとともに出力します。句 5 が使用されない場合、これは空です。 @fig:ulc-capture のステップでは名前が 1 回変更され、両方がキャプチャする 2 つのバインダーを持つ用語では 2 回名前が変更されます。

```text
(λy.xy)[x := y] = λy'.yy' [rename λy to λy']
(λy.λy'.xyy')[x := yy'] = λy''.λy'''.yy'y''y''' [rename λy to λy'' rename λy' to λy''']
(λy.yx)[x := z] = λy.yz []
(λx.yx)[x := z] = λx.yx []
(λz.xz)[x := y] = λz.yz []
```

2 行目では、最初の新しい名前 $y'$ は $N = y y'$ では空いているため、5 節では $\lambda y$ に対して $y''$ を採用します。内側の $\lambda y'$ の場合、候補は $y''$、$y'''$ などです。 $y''$ は本体内でフリーになったので、句 5 は $y'''$ を受け取ります。最後の 3 行は名前を変更する必要はありません。 3 行目と 5 行目では、$N$ では束縛変数が自由ではなく、4 行目では $x$ が束縛されているため、節 3 では項がそのまま残されています。

## 置換補題

続けて行われた 2 つの交代は、2 番目の交代が最初の交代に押し込まれた場合に交換できます。以下の合流の証明はこの補題に基づいています。

::: theorem thm:ulc-substitution-lemma (置換補題)
$x \neq y$ を $x \notin \operatorname{FV}(L)$ の変数とします。次に、すべての項 $M$ および $N$ について、
$$ M[x := N][y := L] = M[y := L][x := N[y := L]]. $$ {#eq:ulc-substitution-lemma}
:::

::: proof
2 つの事実が最初に表示され、それぞれが $M$ のサイズに関する帰納法によって決まります。 $x \notin \operatorname{FV}(M)$の場合は$M[x := N] = M$。そして、$M =_\alpha M'$ の場合は、$M[x := N] =_\alpha M'[x := N]$ となるため、置換は α (@exr:ulc-substitution-alpha) までの項で明確に定義されます。

2 番目の事実により、$M$ を α に相当する項に置き換えると、両辺は α までしか変化しません。したがって、@sec:ulc-terms の規則により、$x$ および $y$ とは異なる $M$ のバインドされた変数を取得することができ、$N$ または $L$ では解放されません。このようなバインド変数 $z$、$x$ または $y$ に等しい $u$、および $z$ が自由ではない各項 $Q$ について、
$$ (\lambda z.P)[u := Q] = \lambda z.(P[u := Q]), $$ {#eq:ulc-under-lambda}
$u \in \operatorname{FV}(P)$ の場合は @def:ulc-substitution の条項 4 によって、$u \notin \operatorname{FV}(P)$ の場合は条項 3 と最初の事実によって。したがって、$\lambda$ または $M$ では、条項 5 は必要ありません。

次に、$M$ のサイズを推定します。

$M = x$ の場合、両側は $N[y := L]$ になります。 $M = y$ の場合、左側は $y \neq x$ なので $y[y := L] = L$ で、右側は最初の事実から $x \notin \operatorname{FV}(L)$ なので $L[x := N[y := L]] = L$ です。 $M$ が別の変数 $z$ の場合、両側は $z$ になります。 $M = P Q$ の場合、両側が条項 2 によって分割され、$P$ と $Q$ の帰納仮説によって結果が得られます。 $M = \lambda z.P$ の場合、$z$ は $N$、$L$、または $N[y := L]$ で空いていないため、@eq:ulc-under-lambda は $\lambda$ 内の各側で両方の置換を取得します。
$$ (\lambda z.P)[x := N][y := L] = \lambda z.P[x := N][y := L] = \lambda z.P[y := L][x := N[y := L]], $$
$P$ の帰納仮説と @def:ulc-alpha の節 3 により、右辺は $(\lambda z.P)[y := L][x := N[y := L]]$ になります。
:::

::: lean thm:ulc-substitution-lemma
:::

条件 $x \notin \operatorname{FV}(L)$ は削除できません (@exr:ulc-substitution-lemma-fails)。パッケージのテスト `TestSubstitutionLemma` は、$N$ の 3 つの選択肢と $L$ の 2 つの選択肢について、$x$、$y$、$z$ の間の自由変数を使用して、$M$ からサイズ $5$ までのすべての条件で @eq:ulc-substitution-lemma をチェックします。

::: check chk:ulc-substitution
1. $(\lambda z.x z)[x := z w]$ を計算します。
2. $(x(\lambda x.x))[x := y]$ を計算します。
3. @def:ulc-substitution のどの条項が $(\lambda y.y)[x := y]$ に適用され、結果はどうなりますか?
:::
