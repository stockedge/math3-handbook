---
title: デ・ブルーイン指数
---

バインドされた変数の名前によって、最後の 2 つのセクションのすべての作業 (α 等価性、名前変更、および両方を非表示にする規則) が行われます。デ・ブルーインは名前を削除した。バインドされた変数は、どの $\lambda$ がバインドするかを示す数値として書き込まれます。この場合、α に相当する項は同じであり、置換の際に名前を変更する必要はありません。

## 指数

用語のツリーでは、バインドされたオカレンスからその $\lambda$ までのパスは、他のいくつかの $\lambda$ ノードを通過します。それらの番号によってバインダーが固定されます。オカレンスの上にある最も近い $\lambda$ の場合は $0$、次の $1$ の場合は $1$ などとなります。

::: definition def:ulc-de-bruijn (デ・ブライン指数)
インデックス付きの項は次の規則によって定義されます。各自然数 $i$ は項、各変数 $x$ は項、$M$ と $N$ が項の場合、$\lambda.M$ と $M N$ は項です。名前のリスト $\Gamma = x_{n-1}, \dots, x_1, x_0$ の下にある名前付き用語 $M$ の翻訳 $\ulcorner M \urcorner_\Gamma$ (最後は $x_0$) は、$M$ での再帰によって定義されます。

1. すべての $k < i$ の $x = x_i$ および $x \neq x_k$ の場合は $\ulcorner x \urcorner_\Gamma = i$、$x$ が $\Gamma$ にない場合は $\ulcorner x \urcorner_\Gamma = x$。
2. $\ulcorner M N \urcorner_\Gamma = \ulcorner M \urcorner_\Gamma\, \ulcorner N \urcorner_\Gamma$;
3. $\ulcorner \lambda x.M \urcorner_\Gamma = \lambda.\ulcorner M \urcorner_{\Gamma, x}$。

$M$ の変換は、空のリストを含む $\ulcorner M \urcorner = \ulcorner M \urcorner_{\varnothing}$ です。バインドされたオカレンスを置き換える番号は、その **de Bruijn インデックス** です。つまり、オカレンスとそのバインダーとの間に厳密に存在する $\lambda$ ノードの数です。
:::

::: lean def:ulc-de-bruijn
:::

リスト $\Gamma$ は、現在の場所より上の $\lambda$ ノードの名前を保持します。最後に最も近いものです。自由変数はその名前を保持します。 Lean のインデックスと同様に、インデックスは $0$ から始まります。デ・ブルイン自身は$1$ [@debruijn1972]でスタート。たとえば、
$$ \ulcorner \lambda x.x(\lambda y.y x)z \urcorner = \lambda.0\,(\lambda.0\,1)\,z. $$
最初の $x$ は 1 つの $\lambda$ の下にあり、それ自体が $0$ になります。 2 番目の $x$ は $\lambda y$ の下にあり、その下に $\lambda x$ があるため、$1$ になります。 @fig:ulc-de-bruijn は、この用語と α に相当する用語を同じ翻訳で示しています。パッケージで出力されるその他の例:

```text
S = λx.λy.λz.xz(yz)   λ.λ.λ.2 0 (1 0)
K = λx.λy.x           λ.λ.1
Ω = (λx.xx)(λx.xx)    (λ.0 0) (λ.0 0)
λf.λx.f(fx)           λ.λ.1 (1 0)
λx.x(λy.xy)y          λ.0 (λ.1 0) y
```

::: figure fig:ulc-de-bruijn {fig=f7-ulc-de-bruijn width=1.0}
左右は、$\lambda x.x(\lambda y.y x)z$ と $\lambda u.u(\lambda v.v u)z$ のツリーとそのバインディングです。中央、de Bruijn インデックスを持つ両方のツリー: 各バインドされたオカレンスは、そのバインダーとの間の $\lambda$ ノードの数を保持し、空き $z$ はその名前を保持します。どちらの用語も $\lambda.0\,(\lambda.0\,1)\,z$ に変換されます。
:::

## インデックスのシフトと置換

インデックスは $\lambda$ ノードをカウントするため、用語が $\lambda$ の下に移動すると変更されます。 $N$ がもう 1 つの $\lambda$ の下に置かれる場合、$N$ の外を指す $N$ の各インデックスは $1$ ずつ増加する必要があり、$N$ 内の $\lambda$ を指すインデックスはそのままでなければなりません。シフトはこれを行います。

::: definition def:ulc-shift (インデックスのシフトと置換)
整数 $d$ および $c \ge 0$ の場合、シフト $\mathrm{shift}^d_c(M)$ は、少なくともカットオフ $c$ である $M$ の各インデックスに $d$ を追加します。
$$ \mathrm{shift}^d_c(i) = \begin{cases} i + d & \text{if } i \ge c, \\ i & \text{if } i < c, \end{cases} \qquad \mathrm{shift}^d_c(x) = x, $$
$$ \mathrm{shift}^d_c(\lambda.M) = \lambda.\mathrm{shift}^d_{c+1}(M), \qquad \mathrm{shift}^d_c(M N) = \mathrm{shift}^d_c(M)\, \mathrm{shift}^d_c(N). $$
インデックス $j$ の $N$ の置換 $M[j := N]$ は次のとおりです。
$$ i[j := N] = \begin{cases} N & \text{if } i = j, \\ i & \text{if } i \neq j, \end{cases} \qquad x[j := N] = x, $$
$$ (\lambda.M)[j := N] = \lambda.(M[j + 1 := \mathrm{shift}^1_0(N)]), \qquad (M P)[j := N] = M[j := N]\; P[j := N]. $$
インデックスの β のステップは次のとおりです。
$$ (\lambda.M)\, N \;\to\; \mathrm{shift}^{-1}_0\big(M[0 := \mathrm{shift}^1_0(N)]\big). $$ {#eq:ulc-beta-indices}
:::

::: lean def:ulc-shift
:::

$\lambda$ では、その下のインデックスが期間内のバインダーを指すようになるため、カットオフは $1$ ずつ増加します。置換では、置換される変数のインデックスは、各 $\lambda$ の下で $1$ ずつ増加し、自由なインデックスを指すように $N$ は $1$ だけシフトされます。 @eq:ulc-beta-indices では、$\lambda$ が消えるため、それを超えたボディのインデックスは $1$ だけ下がります。引数は最初に上にシフトされるため、この引き下げにより引数はそのまま残ります。次のアルゴリズムはこれら 3 つの定義です。 @alg:ulc-parse が翻訳を提供します。

::: algorithm alg:ulc-subst (インデックスのシフトと置換)
1. 入力: インデックス付きの用語 $M$、シフトの場合は $d, c$、または置換の場合は $j, N$
2. シフト: $M$ のツリーを歩きます。インデックス $i \ge c$ に $i + d$ と書き込みます。 $\lambda$ の下で $c + 1$ を続けます
3. 代わりに、$M$ の木を歩きます。インデックス $j$ に $N$ と書き込みます。 $\lambda$ の下で $j + 1$ と $\mathrm{shift}^1_0(N)$ を続けます
4. β: $(\lambda.M) N$ の場合、$\mathrm{shift}^{-1}_0(M[0 := \mathrm{shift}^1_0(N)])$ を返します
:::

::: lean alg:ulc-subst
:::

```go file=examples/F7/ulc/subst.go region=shift
// Shift adds d to each index of m that is at least the cutoff c. Indices
// below c are bound inside m and stay as they are.
func Shift(d, c int, m *Term) *Term {
    switch m.Kind {
    case Var:
        if m.Index >= c {
            return &Term{Kind: Var, Index: m.Index + d, Name: m.Name}
        }
        return m
    case Lam:
        return &Term{Kind: Lam, Name: m.Name, Body: Shift(d, c+1, m.Body)}
    case App:
        return A(Shift(d, c, m.Fun), Shift(d, c, m.Arg))
    }
    return m
}

```

```go file=examples/F7/ulc/subst.go region=subst
// Subst replaces the index j in m by n. Under a λ the index of the same
// variable is j+1, and the free indices of n go up by 1.
func Subst(j int, n, m *Term) *Term {
    switch m.Kind {
    case Var:
        if m.Index == j {
            return n
        }
        return m
    case Lam:
        return &Term{Kind: Lam, Name: m.Name, Body: Subst(j+1, Shift(1, 0, n), m.Body)}
    case App:
        return A(Subst(j, n, m.Fun), Subst(j, n, m.Arg))
    }
    return m
}

// Beta gives the result of applying λ.m to n: it puts n for the index 0 in
// the body m, and lowers the other free indices of the body by 1, since the λ
// is gone.
func Beta(m, n *Term) *Term {
    return Shift(-1, 0, Subst(0, Shift(1, 0, n), m))
}

```

パッケージのテストでは 3 つのケースが出力されます。ステップ $(\lambda.\lambda.1\,0)\,y \to \lambda.y\,0$ は、名前変更されていない @fig:ulc-capture、$(\lambda x.\lambda y.x y)\,y \to \lambda y'.y y'$ のステップです。バインドされた変数には衝突する名前がないため、空き $y$ はキャプチャできません。そして、インデックス $0$ がそれを指す $M = 0\,(\lambda.0\,1)\,z$ の場合、
$$ \mathrm{shift}^1_0(M) = 1\,(\lambda.0\,2)\,z, \qquad M[0 := w] = w\,(\lambda.0\,w)\,z. $$

::: proposition prop:ulc-shift (シフト構成)
インデックス付きの各用語 $M$ と各 $c \ge 0$ について:

1. $\mathrm{shift}^0_c(M) = M$;
2. $d, e \ge 0$の場合は$\mathrm{shift}^d_c(\mathrm{shift}^e_c(M)) = \mathrm{shift}^{d+e}_c(M)$。
3. $\mathrm{shift}^{-1}_c(\mathrm{shift}^1_c(M)) = M$。
:::

::: proof
$\lambda$ ではカットオフが変化するため、$M$ での誘導により、すべての $c$ を一度に実行します。インデックス $i$ の場合: パート 1 では、$i + 0 = i$。パート 2 では、$i \ge c$ の場合は $i + e \ge c$ となるため、両側は $i + e + d$ になります。 $i < c$ の場合、両側は $i$ です。パート 3 では、$i \ge c$ の場合は $i + 1 \ge c$、結果は $i + 1 - 1 = i$ になります。 $i < c$ の場合、どちらのシフトも $i$ を変更しません。変数はシフトごとに変化しません。 $\lambda.M$ および $M N$ の場合、$\lambda$ の下にカットオフ $c + 1$ を設定した帰納法仮説により結果が得られます。
:::

::: lean prop:ulc-shift
:::

## 名前に戻る

インデックス付きの用語を出力するには、各 $\lambda$ に再度名前が必要です。パッケージには、$\lambda$ ごとに付けられた名前がヒントとして残されています。前後の変換は 1 つのアルゴリズムです。

::: algorithm alg:ulc-parse (Parse, translate and print) {lean="none: the algorithm reads and prints strings, and no parser or printer for terms is written in Lean yet"}
1. 入力: 文字列としての名前付き用語 $M$
2. @sec:ulc-terms の括弧に関する規則に従って、$M$ をそのツリーに解析します。
3. @def:ulc-de-bruijn によってツリーをインデックスに変換し、現在の場所より上の $\lambda$ ノードの名前のリスト $\Gamma$ を維持します
4. インデックス付きの用語を出力するには、上記の $\lambda$ ノードに与えられた名前のリストを使用してそのツリーをたどります。
5. $\lambda$ でそのヒントを取得し、プライムを追加します。ヒントは本体内で発生し、この $\lambda$ の外側にバインドされている変数の名前であるか、フリーです。
6. インデックス $i$ で、リストの末尾から名前番号 $i$ を出力します。
:::

```go file=examples/F7/ulc/term.go region=toindex
// ToIndex translates a named term to indices. A variable bound by the k-th
// enclosing λ, counted from 0 at the nearest, gets the index k; a free
// variable keeps its name.
func ToIndex(m *Named) *Term { return toIndex(m, nil) }

func toIndex(m *Named, env []string) *Term {
    switch m.Kind {
    case Var:
        for k := len(env) - 1; k >= 0; k-- {
            if env[k] == m.Name {
                return &Term{Kind: Var, Index: len(env) - 1 - k, Name: m.Name}
            }
        }
        return F(m.Name)
    case Lam:
        return LN(m.Name, toIndex(m.Body, append(env[:len(env):len(env)], m.Name)))
    }
    return A(toIndex(m.Fun, env), toIndex(m.Arg, env))
}

```

```go file=examples/F7/ulc/term.go region=tonamed
// ToNamed translates a term with indices back to names. Each λ takes its hint
// (or x when it has none), with primes added until the name differs from
// every name that the body uses for another variable, free or bound
// outside. So no variable is captured, and ToIndex(ToNamed(m)) equals m.
func ToNamed(m *Term) *Named { return toNamed(m, nil) }

func toNamed(m *Term, env []string) *Named {
    switch m.Kind {
    case Var:
        if m.Index >= len(env) {
            panic(fmt.Sprintf("loose index %d", m.Index))
        }
        return NVar(env[len(env)-1-m.Index])
    case Free:
        return NVar(m.Name)
    case Lam:
        x := m.Name
        if x == "" {
            x = "x"
        }
        used := outside(m.Body, 0, env)
        for used[x] {
            x += "'"
        }
        return NLam(x, toNamed(m.Body, append(env[:len(env):len(env)], x)))
    }
    return NApp(toNamed(m.Fun, env), toNamed(m.Arg, env))
}

// outside gives the names that the body of a λ at depth d prints for the
// variables it does not bind itself.
func outside(m *Term, d int, env []string) map[string]bool {
    out := map[string]bool{}
    var walk func(m *Term, d int)
    walk = func(m *Term, d int) {
        switch m.Kind {
        case Var:
            if k := m.Index - d - 1; k >= 0 && k < len(env) {
                out[env[len(env)-1-k]] = true
            }
        case Free:
            out[m.Name] = true
        case Lam:
            walk(m.Body, d+1)
        case App:
            walk(m.Fun, d)
            walk(m.Arg, d)
        }
    }
    walk(m, d)
    return out
}

```

テスト `TestRoundTrip` は、@sec:ulc-strategies の 20 個の用語について、印刷された用語がそれ自体として読み戻されること、および名前への翻訳と逆の翻訳によって同じ用語がインデックス付きで得られることをチェックします。

::: theorem thm:ulc-de-bruijn (Names and indices) {lean="none: only part 1 is in reach; part 2, that substitution commutes with the de Bruijn translation, needs a long proof over the two syntaxes"}
1. 名前付き用語 $M$ および $N$、$\ulcorner M \urcorner = \ulcorner N \urcorner$ の場合に限り、$M =_\alpha N$。
2. 置換は翻訳と互換性があります: 名前付き用語 $M$、$N$ および変数 $x$ の場合、
$$ \ulcorner M[x := N] \urcorner = \mathrm{shift}^{-1}_0\big(\ulcorner M \urcorner_{x}[0 := \mathrm{shift}^1_0(\ulcorner N \urcorner)]\big). $$
:::

パート 2 では、名前のステップ $(\lambda x.M) N \to M[x := N]$ とインデックスのステップ @eq:ulc-beta-indices が同じ用語を与えると述べています。したがって、次のセクションの理論はどちらの形式でも行うことができます。

::: proof
パート 1 を証明し、パート 2 は @exr:ulc-de-bruijn-proof に任せます。 $M$ のサイズに関する帰納法により、すべてのリスト $\Gamma$ が一度に $\ulcorner M \urcorner_\Gamma = \ulcorner N \urcorner_\Gamma$ の場合にのみ $M =_\alpha N$ になることを証明します。変数と適用は、@def:ulc-alpha および @def:ulc-de-bruijn の第 1 節と第 2 節に続きます。 $\lambda x.P$ および $\lambda y.Q$ の場合、$z$ を項にも $\Gamma$ にも出現しない変数とします。バインドされた変数とその出現箇所の名前をどこにも出現しない変数に変更しても、インデックスは変更されません。
$$ \ulcorner \lambda x.P \urcorner_\Gamma = \lambda.\ulcorner P \urcorner_{\Gamma, x} = \lambda.\ulcorner P\{z/x\} \urcorner_{\Gamma, z}, $$
$\lambda y.Q$ についても同様です。したがって、変換は $\ulcorner P\{z/x\} \urcorner_{\Gamma, z} = \ulcorner Q\{z/y\} \urcorner_{\Gamma, z}$ の場合およびその場合にのみ等しくなります。これは、帰納法仮説により、$P\{z/x\} =_\alpha Q\{z/y\}$ の場合およびその場合にのみ成立します。つまり、@def:ulc-alpha の条項 3 により、$\lambda x.P =_\alpha \lambda y.Q$ の場合およびその場合に限り、等しくなります。
:::

テスト `TestSubstNamedAgrees` は、$N$ の 4 つの選択肢について、$x$ と $y$ の間の自由変数を使用して、サイズ $5$ までのすべての項 $M$ について @thm:ulc-de-bruijn のパート 2 をチェックします。 De Bruijn は、最初のプルーフ チェッカー [@debruijn1972] の 1 つである Automath のインデックスを作成しました。F4 の [[de-bruijn-criterion|de Bruijn criterion]] の同じ de Bruijn です。 Lean のカーネル (@def:tac-proof-kernel) は、このセクションのインデックス $i$ を持つバインド変数を `bvar i` として保存し、一意の名前を持つ自由変数を `fvar` として保存します。バインドされた変数のインデックスと自由な変数の名前のこの組み合わせは、ローカルで名前なしと呼ばれます。

```lean
import Lean
open Lean Elab Term Meta in
#eval show TermElabM Unit from do
  let e ← instantiateMVars (← elabTerm (← `(fun (f : Nat → Nat) (x : Nat) => f x)) none)
  IO.println (repr e.bindingBody!.bindingBody!)
```

```text
Lean.Expr.app (Lean.Expr.bvar 1) (Lean.Expr.bvar 0)
```

`f` および `x` という名前は、パッケージと同様に、印刷用のヒントとしてのみ保持されます。本体 `f x` は `app (bvar 1) (bvar 0)` です。

::: check chk:ulc-de-bruijn
1. $\lambda x.\lambda y.y x$ と $\lambda f.\lambda x.f(f x)$ をインデックスに変換します。
2. $\lambda.\lambda.0\,(1\,0)$ を名前に戻します。
3. $\mathrm{shift}^2_1(\lambda.0\,1\,2)$ を計算します。
:::
