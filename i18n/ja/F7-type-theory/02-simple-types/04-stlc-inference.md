---
title: 型推論
---

このセクションでは、Curry スタイルの純粋な λ 項について、それがどのような型を持っているかを尋ねます。これは、質問を型間の一連の方程式に変換し、ロビンソンの統一によって解き、型付け可能な項には 1 つの型があり、そのすべての型がインスタンスであることを証明します。アルゴリズムは、各方程式と解の各ステップを出力します。

## 置換とインスタンス

型の置換は、有限個の型変数から型へのマップ $s$ です。これは、ドメイン内の $A$ の各変数 $\alpha$ に $s(\alpha)$ を置くことによって、型 $A$ に作用し、基本型と他の変数はそのままにします。結果は$s(A)$です。タイプ $A$ は、何らかの置換 $s$ に対する $A = s(B)$ の場合、タイプ $B$ のインスタンスです。したがって、$o \to (o \to o) \to o$ は、$s(\alpha) = o$ および $s(\beta) = o \to o$ を含む $\alpha \to \beta \to \alpha$ のインスタンスであり、$\alpha \to \alpha$ は $\alpha \to \beta$ のインスタンスですが、その逆はありません。 2 つの型がそれぞれ他の型のインスタンスである場合、それらは変数の名前が異なるだけです。

置換により派生が維持されます。$\Gamma \vdash M : A$ の場合は $s(\Gamma) \vdash M : s(A)$、$s(\Gamma)$ は $s$ を $\Gamma$ の各型に適用します。各ルールはルールのままであるため、派生内のすべての型に $s$ を適用すると、新しい派生が得られます。したがって、閉じた用語の型はインスタンスの下で閉じられており、「$M$ にはどの型があるのか​​?」という質問に対する最良の答えになります。は 1 つのタイプであり、他のすべてはインスタンスとして含まれます。

::: definition def:stlc-unifier (ユニファイアとプリンシパルのタイプ)
1. 型方程式は型のペアであり、$A = B$ と書かれます。方程式タイプの有限集合 $E$ の **unifier** は、$E$ 内の各方程式 $A = B$ に対する $s$ と $s(A) = s(B)$ の置換です。
2. $E$ の単一化子 $\sigma$ は、$E$ のすべての単一化子 $s$ がそれを因数分解する場合に最も一般的です。つまり、すべてのタイプ $A$ の $s(A) = s(\sigma(A))$ です。
3. 閉じた純粋項 $M$ の **主型** は、$\vdash M : A$ を持つ $A$ 型であり、$\vdash M : B$ を持つすべての型 $B$ は $A$ のインスタンスになります。
:::

::: lean def:stlc-unifier
:::

アイデンティティ $\lambda x.x$ にはプリンシパル タイプ $\alpha \to \alpha$ があります。その各タイプは、一部の $B$ (インスタンス $\alpha := B$) に対して $B \to B$ です。 1 つの項の 2 つの主タイプは相互のインスタンスであるため、それらは変数の名前が異なるだけであり、主タイプについて話します。

パート 2 では、条件は $s = s \circ \sigma$ であるため、$s$ は最初に $\sigma$ が行うことを実行し、その後さらに実行します。したがって、$s(A)$ は、すべての $A$ に対する $\sigma(A)$ のインスタンスです。最も一般的な単一化子は、最小限の選択を行います。

## タイプの方程式

閉じた項 $M$ を入力するには、$M$ の各バインド変数に新しい型変数 ($\lambda$ ごとに 1 つ) を与え、$M$ の各アプリケーションにその値の新しい型変数を与えます。次に、@def:stlc-typing のルールにより、各サブタームのタイプが何でなければならないかが決まります。部分項 $P$ の型 $\tau(P)$ は、$P$ が変数 $x$ である場合、$x$ の変数です。 $P = \lambda x.Q$、$t_x$が$x$の変数の場合は$t_x \to \tau(Q)$、$P$がアプリケーション$Q R$の場合は新しい変数$t_P$になります。各アプリケーション $Q R$ は次の方程式を与えます。
$$ \tau(Q) = \tau(R) \to t_{Q R}, $$
これは、$Q$ が $R$ の型を $Q R$ の型に変換する関数であることを示しています。これらの方程式のセット $E(M)$ には、$M$ のアプリケーションごとに 1 つの方程式があります。

パッケージの関数 `Equations` は、項全体にわたって 1 回のウォークで $\tau(M)$ と $E(M)$ を計算します。

$S = \lambda x.\lambda y.\lambda z.x z(y z)$ の場合、$x$、$y$、および $z$ の変数は $t_1$、$t_2$、および $t_3$ であり、アプリケーション $x z$、$y z$、および $x z(y z)$ は、$t_4$、$t_5$、および $t_6$ を取得します。 3 つの方程式は次のとおりです。
$$ t_1 = t_3 \to t_4, \qquad t_2 = t_3 \to t_5, \qquad t_4 = t_5 \to t_6, $$
そして$\tau(S) = t_1 \to t_2 \to t_3 \to t_6$。

::: proposition prop:stlc-equations (Types are the solutions of the equations) {lean="none: the type equations are defined on named terms with distinct bound variables, and the proof of both parts is long"}
$M$ を、境界変数がすべて異なる閉じた純粋項とし、上記と同様に $\tau(M)$ および $E(M)$ とします。

1. $s$ が $E(M)$ の統一子の場合、$\vdash M : s(\tau(M))$。
2. $\vdash M : B$ の場合、$E(M)$ と $s(\tau(M)) = B$ のユニファイア $s$ が存在します。
:::

::: proof
$M$ のサブターム $P$ の場合、$\Gamma_P$ を、$P$ 上の $\lambda$ によってバインドされる各変数にその型変数を与えるコンテキストとします。パート 1 は、各部分項 $P$ のステートメント $s(\Gamma_P) \vdash P : s(\tau(P))$ から続き、これは $P$ の帰納法によって証明されます。変数の場合、それはルール変数です。 $P = \lambda x.Q$ の場合は、${\to}\mathrm{I}$ による $Q$ のステートメント (コンテキストは $\Gamma_P, x : t_x$) の後に続きます。 $P = Q R$ の場合、$Q$ および $R$ のステートメントは、タイプ $s(\tau(Q))$ および $s(\tau(R))$ を与えます。また、$s$ は単一化子であるため、$s(\tau(Q)) = s(\tau(R)) \to s(t_P)$ になります。したがって、${\to}\mathrm{E}$が適用されます。 $P = M$ の場合、コンテキストは空です。

パート 2 では、$\vdash M : B$ の派生を取得します。 $M$ の各部分項 $P$ は、ルールが項のツリーに従うため、導出の 1 つの判断の項となります。 $M$ の各 $\lambda x$ は、$x$ に型を与える 1 つのルール ${\to}\mathrm{I}$ によって分解されます。この$x$のタイプを$s(t_x)$、アプリケーション$P$の判定のタイプを$s(t_P)$とする。 $P$ の帰納法により、$P$ の判定は $s(\tau(P))$ 型になります。ルートでは $s(\tau(M)) = B$ になります。アプリケーション $Q R$ の場合、ルール ${\to}\mathrm{E}$ により $Q$ にタイプ $s(\tau(R)) \to s(t_{Q R})$ が与えられ、これは $s(\tau(Q))$ でもあるため、$s$ は $Q R$ の式を満たします。
:::

したがって、$M$ の型は $E(M)$ の単一化子の値 $s(\tau(M))$ であり、それらを見つけることはツリー間の方程式を解くことになります。

## 統一

::: algorithm alg:stlc-infer (統合による型推論)
入力: 閉じた純粋項 $M$。出力: $M$ の主な型、または $M$ には型がないという回答。

1. $M$ のバインドされた変数の名前を変更して、すべて異なるものにします。 $\tau(M)$ とリスト $E = E(M)$ を計算し、$\sigma$ を空の置換とします。
2. $E$ が空の場合は停止します。出力は $\sigma(\tau(M))$ で、その変数の名前は最初に出現する順序で $\alpha, \beta, \gamma, \dots$ に変更されます。
3. 最初の方程式 $A = B$ から $E$ を取り出します。
4. $A$ と $B$ が同じタイプの場合、方程式を削除します。
5. それ以外の場合、一方が変数 $\alpha$ で、もう一方が型 $C$ の場合: $C$ で $\alpha$ が発生すると、失敗します。そうでない場合は、$E$ のすべての式とすべてのタイプ $\sigma(\beta)$ に $\alpha$ の $C$ を入力し、$\alpha \mapsto C$ を $\sigma$ に加算します。
6. それ以外の場合、$A = A_1 \to A_2$ と $B = B_1 \to B_2$ の場合は、2 つの方程式 $A_1 = B_1$ と $A_2 = B_2$ を $E$ の前に置きます。
7. それ以外の場合は失敗します。方程式は、基本タイプを別の基本タイプまたは矢印に等しく設定します。
8. ステップ 2 に進みます。
:::

::: lean alg:stlc-infer
:::

ステップ 5 は変数を解決するステップであり、その中のテストは発生チェックです。項 $\lambda x.x x$ の方程式 $t_1 = t_1 \to t_2$ はそこでは成立しません。どの木も、それを適切な部分として持つ木と同等ではありません。ステップ 4 ～ 7 は関数 `Unify` で、各ステップでログの 1 行を書き込みます。ステップ 4 は「drop」、ステップ 5 は「put」、ステップ 6 は「split」、そして「fail」です。

```go file=examples/F7/stlc/infer.go region=stlc-unify
// Unify solves the equations by Robinson's method and logs each step. It
// takes the first equation: if both sides are equal it drops it; if one side
// is a variable that does not occur in the other side, it puts the other
// side for the variable everywhere; if both sides are arrows it replaces the
// equation by the equations of the two halves; otherwise there is no
// solution.
func Unify(eqs []Equation, log *[]string) (Subst, error) {
    s := Subst{}
    todo := append([]Equation(nil), eqs...)
    for len(todo) > 0 {
        e := todo[0]
        todo = todo[1:]
        l, r := e.L, e.R
        switch {
        case TEqual(l, r):
            *log = append(*log, "drop "+e.String())
        case l.Kind == TVar || r.Kind == TVar:
            if l.Kind != TVar {
                l, r = r, l
            }
            if occurs(l.Name, r) {
                *log = append(*log, fmt.Sprintf("fail %s: %s occurs in %s", e, l, r))
                return nil, fmt.Errorf("no solution: %s occurs in %s", l, r)
            }
            *log = append(*log, fmt.Sprintf("put %s for %s", r, l))
            one := Subst{l.Name: r}
            for x, b := range s {
                s[x] = one.Apply(b)
            }
            s[l.Name] = r
            for k := range todo {
                todo[k] = Equation{one.Apply(todo[k].L), one.Apply(todo[k].R)}
            }
        case l.Kind == r.Kind && l.Kind != Base:
            *log = append(*log, "split "+e.String())
            todo = append([]Equation{{l.L, r.L}, {l.R, r.R}}, todo...)
        default:
            *log = append(*log, "fail "+e.String())
            return nil, fmt.Errorf("no solution: %s", e)
        }
    }
    return s, nil
}

```

::: proposition prop:stlc-unification (Robinson's unification) {lean="none: the proof of termination and of the most general unifier needs a long measure argument on the equations"}
@alg:stlc-infer のステップ 3 ～ 8 は、方程式型の有限リスト $E$ ごとに停止します。失敗した場合、$E$ には統一手段がありません。 $E$ が空の状態で停止した場合、置換 $\sigma$ は、最初に使用したリストの最も一般的な統合子になります。
:::

::: proof
終了の場合、ラウンド開始時の $E$ 内の異なる型の変数の数を $v$ とし、選択した方程式を含めます。 $n$ をその時点の $E$ 内のシンボルの数とし、各原子と各矢印をシンボルとします。ステップ 4 では、$v$ は増加せず、$n$ は減少します。ステップ 5 は $v$ を下げます。その後、$\alpha$ は $E$ で発生しなくなります。これは、$C$ がその発生ごとに配置され、$C$ には $\alpha$ が含まれておらず、$C$ の変数が以前は $E$ にあったためです。ステップ 6 では、$v$ は変更せず、$n$ を $A$ と $B$ の 2 つの矢印である $2$ だけ下げます。したがって、ペア $(v, n)$ は停止しない各ステップで辞書編集順に下がり、この順序で厳密に減少する自然数のペアのシーケンスは有限です。

残りについては、$E_0$ を開始リストとし、$\sigma$ の領域内の $\alpha$ を含む一連の方程式 $\alpha = \sigma(\alpha)$ に対して $\bar{\sigma}$ を書き込みます。不変条件は次のとおりです。置換 $s$ は、$E \cup \bar{\sigma}$ の単一化子であるとき、正確に $E_0$ の単一化子であり、$\sigma$ の領域内の変数は $E$ またはいずれの型 $\sigma(\beta)$ でも発生しません。 $E = E_0$ と $\sigma$ が空の場合、開始時に保持されます。ステップ 4 では、すべての置換が満たす方程式を削除します。ステップ 6 では、$A_1 \to A_2 = B_1 \to B_2$ を $A_1 = B_1$ および $A_2 = B_2$ に置き換えます。2 つの矢印タイプは、その 2 つの半分が等しい場合、正確に等しくなります。ステップ 5 では、$s$ を $s(\alpha) = s(C)$ に置換すると、各タイプ $D$ の $s(D) = s(D')$ と、$\alpha$ に $C$ を代入することによって、$D$ から派生したタイプ $D'$ が得られます。したがって、$s$ は、$\alpha = C$ と新しい方程式を満たす場合に、古い方程式を正確に満たします。ステップ 5 の後、$\alpha$ は $E$ または $\sigma$ の型では発生せず、$C$ が $E$ にあったため、$C$ には古い $\sigma$ のドメインの変数が含まれません。したがって、不変式の後半も再び成り立ちます。

ステップ 5 が失敗した場合、$C$ と $C \ne \alpha$ で $\alpha$ が発生するため、すべての $s$ について、ツリー $s(C)$ には適切な部分として $s(\alpha)$ が含まれ、$s(\alpha) \ne s(C)$ が含まれます。ステップ 7 が失敗した場合、方程式は 2 つの異なる基本タイプの $o = o'$、または $o = B_1 \to B_2$ または $B_1 \to B_2 = o$ となり、置換によって基本タイプが変更されることはありません。どちらの場合も、$E$ の方程式には単一化子がなく、不変条件により $E_0$ には単一化子がありません。

ステップが $E$ が空の状態で停止する場合、不変条件は、$E_0$ の単一化子が $\bar{\sigma}$ の単一化子であることを示します。 $\sigma(\alpha)$ には $\sigma$ のドメインの変数が含まれていないため、置換 $\sigma$ は $\sigma(\sigma(\alpha)) = \sigma(\alpha)$ の 1 つです。すべての統一子 $s$ は、$\sigma$ のドメイン内の $\alpha$ およびその他の変数 $\sigma(\alpha) = \alpha$ について $s(\alpha) = s(\sigma(\alpha))$ を満たします。したがって、すべてのタイプの $s(\sigma(A)) = s(A)$、$A$、および $\sigma$ が最も一般的です。
:::

::: theorem thm:stlc-principal (Principal types) {lean="none: the proof needs the correctness of unification and of the type equations, which are not yet in Lean"}
閉じた純粋項 $M$ は、@alg:stlc-infer が成功したときに正確に型付け可能であり、出力は $M$ の主型になります。
:::

::: proof
アルゴリズムが失敗した場合、$E(M)$ には @prop:stlc-unification によるユニファイアーがなく、$M$ には @prop:stlc-equations のパート 2 によるタイプがありません。成功すると、最も一般的なユニファイア $\sigma$ または $E(M)$ で終了します。 @prop:stlc-equations、$\vdash M : \sigma(\tau(M))$ のパート 1、およびステップ 2 の変数の名前変更では、名前の変更は置換であるため、これが維持されます。 $\vdash M : B$ の場合、パート 2 では、$s(\tau(M)) = B$ を備えたユニファイア $s$ が提供されます。 $\sigma$ が最も一般的なため、$\sigma(\tau(M))$ のインスタンスである $B = s(\tau(M)) = s(\sigma(\tau(M)))$ になります。
:::

## 走る

パッケージのレポートには、方程式、統合のログ、およびタイプが出力されます。 @fig:stlc-unification は $S$ での実行を設定します。

::: figure fig:stlc-unification {fig=f7-stlc-unification width=1.0}
$S = \lambda x.\lambda y.\lambda z.x z(y z)$ の型推論。左側は、各バインド変数と各アプリケーションの型変数を含む $S$ のツリーです。中央には 3 つの方程式があり、アプリケーションごとに 1 つずつあります。そうです、統合の 3 つのステップ。それぞれのステップで変数の型が設定され、変数の名前が変更された後に生成される主な型が決まります。
:::

`ExampleReport` は 7 つの項で推論を実行します。その出力が始まります

```text
λx.x
  type α → α
λx.λy.x
  type α → β → α
λx.λy.λz.xz(yz)
  equation t1 = t3 → t4
  equation t2 = t3 → t5
  equation t4 = t5 → t6
  put t3 → t4 for t1
  put t3 → t5 for t2
  put t5 → t6 for t4
  type (α → β → γ) → (α → β) → α → γ
```

$I$ と $K$ にはアプリケーションがないため、方程式はなく、型は $\tau$ そのものです。 $S$ の場合、3 つのステップで $t_1$、$t_2$、$t_4$ が順番に解決され、$\sigma(\tau(S))$ は $(t_3 \to t_5 \to t_6) \to (t_3 \to t_5) \to t_3 \to t_6$ となり、名前変更により $\alpha$、$\beta$、$\gamma$ と出力されます。これは、F2 のヒルベルト系の公理 H2 の形状、$(\varphi \to (\psi \to \chi)) \to ((\varphi \to \psi) \to (\varphi \to \chi))$ であり、$K$ の型 $\alpha \to \beta \to \alpha$ は、カリーが 1934 年に見た [@curry1934] の公理 H1 の形状、$\varphi \to (\psi \to \varphi)$ を持っています。 $\lambda f.\lambda x.f(f x)$ では、2 つの方程式は $t_1 = t_2 \to t_3$ と $t_1 = t_3 \to t_4$ です。 $t_1$ が解決されると、2 番目は $t_2 \to t_3 = t_3 \to t_4$ になり、分割により $t_2 = t_3 = t_4$ が強制法されます。独自の値に適用される関数は、その引数とその値の型が同じである必要があります。 $\lambda x.x x$ では、1 つの方程式 $t_1 = t_1 \to t_2$ が発生チェックで失敗します。 $S K K$ での実行には、$5$ 方程式と $15$ ステップがあり、$\alpha \to \alpha$、恒等式のタイプ、$S K K$ が計算する関数 (@exr:stlc-skk) で終わります。

教会スタイルの用語の消去の主タイプは、どの教会スタイル タイプが可能であるかを示します。教会スタイルの $\vdash M : A$ の場合、$A$ は $|M|$ の主タイプのインスタンスです。テスト `TestChurchCurry` は、ある型を別の型と照合する関数 `Instance` を使用して、4 つの項でこれをチェックします。

## レット・アンド・Lean

$i\,i$ には型がないため、$(\lambda i.i\,i)(\lambda x.x)$ という用語には型がありませんが、そのリダクション $\lambda x.x$ には型があります。ここでは $i$ が使用されているように、プログラムでは関数に名前を付け、それを 2 つのタイプで使用することがよくあります。ミルナー言語 ML は、$M$ 内の各 $x$ が $N$ のコピーであるかのように型付けされるフォーム $\operatorname{let} x = N \operatorname{in} M$ を追加します。 $N$ の主な型が最初に計算され、その型変数が一般化され、$M$ 内の $x$ の出現ごとに独自のインスタンス [@milner1978] が取得されます。次に、$\operatorname{let} i = \lambda x.x \operatorname{in} i\,i$ のタイプは $\alpha \to \alpha$ になります。ミルナーは、型付き ML プログラムが実行中に問題を起こさないことを証明し、@alg:stlc-infer を $\operatorname{let}$ に拡張するアルゴリズム W を与えました。 Damas と Milner は 1982 年に、W が依然として主要な型 [@damasmilner1982] を見つけることを証明しました。これはML、OCaml、Haskellの型推論です。 @exr:stlc-milner はそれを通過します。

Lean はプリンシパルの型を推論しません。教会風です。バインダーにタイプがない場合、エラボレータは、ステップ 5 と同様に統合によって、用語の残りの部分から欠落しているタイプを解決します。エラボレータは、F4 が [[elaboration|elaboration]] の下で説明する Lean の一部です。残りの変数を一般化するものではありません。したがって、`#check fun f x => f (f x)` はエラーであり、`f` で関数が予期されているというメッセージが表示されます。`f` の型は何も修正されず、Leanはそれを型変数にしません。第 5 章で説明するように、多態性関数はその型を引数として受け取る必要があります。

```lean
example : (Nat → Nat) → Nat → Nat := fun f x => f (f x)
def twice {α : Type} (f : α → α) (x : α) : α := f (f x)
#check @twice
```

最初の行はチェックします。エラボレーターは、予期される型から `f` および `x` の型を取得します。 2 つ目は暗黙の引数として型変数を与え、`#check @twice` は $\alpha$ をパラメータとして持つ $\lambda f.\lambda x.f(f x)$ の主要な型である `@twice : {α : Type} → (α → α) → α → α` を出力します。

::: check chk:stlc-inference
1. $\lambda x.\lambda y.y x$ の方程式を書き、それを解き、その主型を与えます。
2. $o \to o \to o$ は $\alpha \to \beta \to \alpha$ のインスタンスですか? $(o \to o) \to o \to o$ですか？ $\alpha \to \alpha$ は $\alpha \to \beta \to \alpha$ のインスタンスですか?
3. @alg:stlc-infer のどのステップが $\lambda x.\lambda y.x y(y x)$ で失敗しますか?
:::
