---
title: 「パラメトリック性」
---

$\forall X.X \to X$ 型の項は、$B$ 型と $B$ の要素を受け取り、$B$ の要素を返す必要があります。システム F は、$B$ について何も知りません。システム F には、「$X$ が $\mathrm{Bool}$ であるかどうか」という形式のテストがありません。したがって、返せるものは引数だけです。レイノルズはこのアイデアを定理に変えました。 2 つの型で使用される多態性型の用語は、2 つの型間のあらゆる関係について、関連する引数を関連する結果にマップします。

## タイプ間の関係

このセクションでは、閉じた型には自由型変数はなく、すべての項は閉じられて型付けされています。閉じたタイプ $B$ および $C$ の場合、リレーション $R : B \leftrightarrow C$ は、変換時に閉じられた $(b, c)$ と $\vdash b : B$ および $\vdash c : C$ のペアのセットです。つまり、$(b, c) \in R$、$b =_\beta b'$、および $c =_\beta c'$ の場合、$\vdash b' : B$ と $\vdash c' : C$ の場合は、$(b', c') \in R$ になります。

::: definition def:sysf-relation (関係解釈)
環境 $\rho$ は、有限集合 $\operatorname{dom}(\rho)$ の各型変数 $X$ に、2 つの閉じた型 $\rho_1 X$ および $\rho_2 X$ とリレーション $\rho X : \rho_1 X \leftrightarrow \rho_2 X$ を割り当てます。 $\operatorname{FTV}(A) \subseteq \operatorname{dom}(\rho)$ を備えたタイプ $A$ の場合、$\rho_1 A$ および $\rho_2 A$ を $A$ とし、それぞれの空き $X$ を $\rho_1 X$ および $\rho_2 X$ に置き換えます。関係 $[\![A]\!]\rho : \rho_1 A \leftrightarrow \rho_2 A$ は、$A$ の再帰によって定義されます。
1. $[\![X]\!]\rho = \rho X$;
2. すべての $(a, b) \in [\![A]\!]\rho$ に対して $(f\,a, g\,b) \in [\![B]\!]\rho$ の場合は $(f, g) \in [\![A \to B]\!]\rho$。
3. すべての閉じたタイプ $B$、$C$、およびすべてのリレーション $R : B \leftrightarrow C$ の場合、$(f\,[B], g\,[C]) \in [\![A]\!]\rho[X \mapsto R]$ の場合は $(f, g) \in [\![\forall X.A]\!]\rho$。

ここで、$\rho[X \mapsto R]$ は、$\rho$ と $X$ が $B$、$C$、および $R$ に送信されたものです。クローズドタイプの $A$ の場合は、$[\![A]\!]\rho$ を $\rho$ と書きます。
:::

::: lean def:sysf-relation
:::

第 3 条では、関連する多態性用語は、それらの間のあらゆる関係について、任意の 2 つの型で関連するインスタンスを与えると述べています。 @fig:sysf-relation は、タイプ $X \to X$ の句 2 を描画します。

::: figure fig:sysf-relation {fig=f7-sysf-relation width=1.0}
$X \to X$の関係。左、$R : \mathrm{Nat} \leftrightarrow \mathrm{Bool}$ の関係。$\overline{4}$ までの数字の線として描かれています。$\overline{n}$ は、$n$ が偶数の場合は $\mathrm{true}$ に、$n$ が奇数の場合は $\mathrm{false}$ に関係します。そうです、$(\mathrm{succ}, \mathrm{not})$ のペアは $[\![X \to X]\!]\rho$ と $\rho X = R$ の中にあります。 2 つの破線は、関連するペア $(\overline{1}, \mathrm{false})$ と $(\overline{2}, \mathrm{true})$ の結果です。
:::

第 3 項では、$[\![\forall X.A]\!]\rho$ 自体を含むすべての関係を定量化します。これは暗黙的ですが、循環的ではありません。定義は型の再帰によって行われ、関係 $R$ はより小さい型 $A$ でのみ使用されます。

::: lemma lem:sysf-relation (解釈の性質)
1. 各 $[\![A]\!]\rho$ はリレーション $\rho_1 A \leftrightarrow \rho_2 A$ です。変換中は閉じられます。
2. $A$ で $X$ が空いていない場合は、$[\![A]\!]\rho[X \mapsto R] = [\![A]\!]\rho$。
3. $[\![A[X := B]]\!]\rho = [\![A]\!]\rho[X \mapsto [\![B]\!]\rho]$。$X$ は $\rho_1 B$、$\rho_2 B$、$[\![B]\!]\rho$ に送信されます。
:::

::: proof
各部は$A$の誘導によるものです。
1. $X$ の場合、$\rho X$ はリレーションであるため、これが当てはまります。 $(f, g) \in [\![A \to B]\!]\rho$ と $f =_\beta f'$、$g =_\beta g'$ の場合、$f'\,a =_\beta f\,a$ と $g'\,b =_\beta g\,b$ となるため、$B$ の帰納仮説により $(f'\,a, g'\,b) \in [\![B]\!]\rho$ が得られます。 $\forall$の場合も$f'\,[B] =_\beta f\,[B]$と同様です。
2. 型の関係は、自由変数の $\rho$ の値にのみ依存します。
3. $A = X$ の場合は両側が $[\![B]\!]\rho$ であり、別の変数の場合は両方がその値です。 $\to$ のケースは帰納法仮説から導き出されます。 $A = \forall Y.D$ の場合、$Y$ の名前を $Y \ne X$、$Y \notin \operatorname{dom}(\rho)$、$Y \notin \operatorname{FTV}(B)$ に変更します。次に、$A[X := B] = \forall Y.D[X := B]$、そして各 $R$ に対して、帰納仮説により $[\![D[X := B]]\!]\rho[Y \mapsto R] = [\![D]\!]\rho[Y \mapsto R][X \mapsto [\![B]\!]\rho[Y \mapsto R]]$ が得られます。パート 2 では、$[\![B]\!]\rho[Y \mapsto R] = [\![B]\!]\rho$、および 2 つのアップデートは $X \ne Y$ から移行します。
:::

::: lean lem:sysf-relation
:::

## 抽象化定理

$\operatorname{FTV}(M) \subseteq \operatorname{dom}(\rho)$ を含む $M$ という用語の場合、$\rho_1 M$ と $\rho_2 M$ を $M$ とし、$\rho_1 X$ と $\rho_2 X$ をそのタイプにそれぞれの空き $X$ に置きます。

::: theorem thm:sysf-abstraction (Abstraction theorem) {lean="none: the proof by induction on the typing, with closed substitutions of types and terms, is long"}
$x_1 : C_1, \dots, x_k : C_k \vdash M : A$、$\rho$ を、ドメインに $M$、$A$、および $C_i$ の自由型変数が含まれる環境とする。また、各 $i$ の $(a_i, b_i) \in [\![C_i]\!]\rho$ とする。 $x_i$ の各 $a_i$ を $\vec{x} := \vec{a}$ と書き、$M_1 = (\rho_1 M)[\vec{x} := \vec{a}]$ および $M_2 = (\rho_2 M)[\vec{x} := \vec{b}]$ とします。次に$(M_1, M_2) \in [\![A]\!]\rho$。特に、クローズドタイプ $A$ のクローズドターム $M$ ごとの $(M, M) \in [\![A]\!]$。
:::

::: proof
導出の帰納法により、すべての $\rho$、$\vec{a}$、および $\vec{b}$ を一度に計算します。サブターム $P$ の場合、$P_1$ および $P_2$ は $M_1$ および $M_2$ として定義されます。

$M$ が $x_i$ の場合、$(M_1, M_2) = (a_i, b_i)$ となり、これは仮定により $[\![C_i]\!]\rho$ になります。 $M = P\,N$ と $P : B \to A$ および $N : B$ の場合、帰納仮説により $(P_1, P_2) \in [\![B \to A]\!]\rho$ および $(N_1, N_2) \in [\![B]\!]\rho$ が得られ、節 2 により $(P_1 N_1, P_2 N_2) \in [\![A]\!]\rho$ が得られます。

$A = B \to D$で$M = \lambda y{:}B.P$なら$(a, b) \in [\![B]\!]\rho$にしましょう。次に、$M_1\,a \to_\beta (\rho_1 P)[\vec{x} := \vec{a}, y := a]$、そして $M_2\,b$ についても同様に、$\vec{b}$ と $b$ が当てはまります。 $P$ の帰納仮説は、$y$ のペア $(a, b)$ を使用して、これら 2 つの項を $[\![D]\!]\rho$ に置き、@lem:sysf-relation のパート 1 は $(M_1\,a, M_2\,b)$ をそこに置きます。

$A = \forall X.D$ および $X$ を含む $M = \Lambda X.P$ が $C_i$ に空きがない場合は、$X$ の名前を $X \notin \operatorname{dom}(\rho)$ に変更します。 $B$、$C$を密閉型、$R : B \leftrightarrow C$、$\rho' = \rho[X \mapsto R]$とします。次に、$a_i$ が閉じているため、$M_1\,[B] \to_\beta (\rho'_1 P)[\vec{x} := \vec{a}]$ になります。同様のことが $M_2\,[C]$ にも当てはまります。 $C_i$では$X$が無料ではないため、@lem:sysf-relation、$(a_i, b_i) \in [\![C_i]\!]\rho'$のパート2によって。したがって、$\rho'$ とパート 1 による帰納仮説は $(M_1\,[B], M_2\,[C]) \in [\![D]\!]\rho'$ を与えます。これは、$B$、$C$、$R$、つまり $(M_1, M_2) \in [\![\forall X.D]\!]\rho$ のすべてに当てはまります。

$M = P\,[B]$ と $P : \forall X.D$ および $A = D[X := B]$ の場合、帰納仮説により $(P_1, P_2) \in [\![\forall X.D]\!]\rho$ が得られます。タイプ $\rho_1 B$、$\rho_2 B$ およびリレーション $[\![B]\!]\rho$ を含む条項 3 は、$(P_1\,[\rho_1 B], P_2\,[\rho_2 B]) \in [\![D]\!]\rho[X \mapsto [\![B]\!]\rho]$ を与えます。これは、@lem:sysf-relation のパート 3 による $[\![D[X := B]]\!]\rho$ です。 2 つの用語は $M_1$ と $M_2$ です。
:::

この定理は、システム F のすべての項がそれ自体に関連していることを示しています。これが **パラメトリック性** です。証明には正規化は必要ありません。

## 自由定理

抽象化定理は、項を調べずに、その型から閉じた項に関する事実を与えます。ワドラーはそれらを **自由定理** [@wadler1989b] と呼びました。

::: theorem thm:sysf-identity (Identity) {lean="none: the proof needs the abstraction theorem, which is not yet in Lean"}
$\vdash M : \forall X.X \to X$ の場合、すべての閉じたタイプ $B$ と、タイプ $B$ のすべての閉じた項 $b$ の $M\,[B]\,b =_\beta b$。
:::

::: proof
@thm:sysf-abstraction、$(M, M) \in [\![\forall X.X \to X]\!]$ による。 $R : B \leftrightarrow B$ を、$(u, v)$ と $u =_\beta b$ および $v =_\beta b$ のペアのセット、つまりリレーションとします。 $B$、$B$、$R$ を含む条項 3 は、$\rho X = R$ を含む $(M\,[B], M\,[B]) \in [\![X \to X]\!]\rho$ を与えます。 $(b, b) \in R$ なので、条項 2 は $(M\,[B]\,b, M\,[B]\,b) \in R$ を与えるので、$M\,[B]\,b =_\beta b$ になります。
:::

第 6 章の正規化により、@prop:sysf-booleans のような正規形からの 2 番目の証明が存在します。

タイプ $\forall X.\mathrm{List}\,X \to \mathrm{List}\,X$ の用語 $r$ は、エントリを見ずにリストを再配置します。リストを削除、コピー、または並べ替えることができますが、これはすべてのタイプで同じ方法で行われます。つまり、$\mathrm{map}$と通信します。タイプ $B$ の閉じた $b_1, \dots, b_n$ の場合、標準リスト $[b_1, \dots, b_n]_B$ は $\mathrm{cons}\,[B]\,b_1\,(\cdots (\mathrm{cons}\,[B]\,b_n\,(\mathrm{nil}\,[B])) \cdots)$ です。

::: proposition prop:sysf-map (Free theorem of lists) {lean="none: the proof needs the abstraction theorem, which is not yet in Lean"}
$\vdash r : \forall X.\mathrm{List}\,X \to \mathrm{List}\,X$、$f$ を $B \to C$ 型の閉じた項、$l = [b_1, \dots, b_n]_B$ および $l' = [f\,b_1, \dots, f\,b_n]_C$ とします。それから
$$ \mathrm{map}\,[B]\,[C]\,f\,(r\,[B]\,l) =_\beta r\,[C]\,l'\,[\mathrm{List}\,C]\,(\mathrm{cons}\,[C])\,(\mathrm{nil}\,[C]). $$
:::

::: proof
$R : B \leftrightarrow C$ を、$(u, v)$ と $f\,u =_\beta v$、リレーション、および $\rho X = R$ のペアのセットとする。

まずは$(l, l') \in [\![\mathrm{List}\,X]\!]\rho$。 $D$、$E$をクローズドタイプ、$S : D \leftrightarrow E$、$(c_1, c_2) \in [\![X \to Y \to Y]\!]\rho[Y \mapsto S]$、$(n_1, n_2) \in S$とします。 $\mathrm{cons}\,[B]\,b\,t\,[D]\,c\,n$ は $c\,b\,(t\,[D]\,c\,n)$ に短縮されるため、項 $l\,[D]\,c_1\,n_1$ は $c_1\,b_1\,(\cdots (c_1\,b_n\,n_1) \cdots)$ にβ等しく、$l'\,[E]\,c_2\,n_2$ は $c_2\,(f\,b_1)\,(\cdots (c_2\,(f\,b_n)\,n_2) \cdots)$ に等しくなります。各ペア $(b_i, f\,b_i)$ は $R$ 内にあるため、条項 2 によって、これら 2 つの用語は内側から外側に、@lem:sysf-relation のパート 1 を使用して $S$ によって関連付けられます。

@thm:sysf-abstraction および第 3 条および第 2 条により、$(r\,[B]\,l, r\,[C]\,l') \in [\![\mathrm{List}\,X]\!]\rho$。 $D = E = \mathrm{List}\,C$ および β 等式の関係 $S$ で節 3 を使用し、次に節 2 で節 2 を使用します。
$$ c_1 = \lambda a{:}B.\lambda t{:}\mathrm{List}\,C.\mathrm{cons}\,[C]\,(f\,a)\,t, \qquad c_2 = \mathrm{cons}\,[C], \qquad n_1 = n_2 = \mathrm{nil}\,[C]. $$
$(c_1, c_2)$ のペアは $[\![X \to Y \to Y]\!]\rho[Y \mapsto S]$ 内にあります。$f\,a =_\beta a'$ と $t =_\beta t'$ の場合は、$c_1\,a\,t =_\beta \mathrm{cons}\,[C]\,a'\,t'$ です。つまり$r\,[B]\,l\,[\mathrm{List}\,C]\,c_1\,n_1 =_\beta r\,[C]\,l'\,[\mathrm{List}\,C]\,c_2\,n_2$。左辺は、$\mathrm{map}$ の定義により $\mathrm{map}\,[B]\,[C]\,f\,(r\,[B]\,l)$ とβ等しくなります。
:::

右側は、$\mathrm{cons}$ と $\mathrm{nil}$ を使用してリスト $r\,[C]\,l'$ を再構築します。 $r\,[C]\,l'$ が標準リストと β 等しい場合、再構築により同じリストが得られ、定理により標準リスト (@fig:sysf-free-theorem) では $\mathrm{map}\,f \circ r_B = r_C \circ \mathrm{map}\,f$ となります。関数 `FreeTheorem` は、消去された項に関する方程式をテストします。

```go file=examples/F7/sysf/reduce.go region=sysf-free
// FreeTheorem gives the erased normal forms of map f (r l) and
// r l' [List] cons nil, for l = [u, v, w] and l' = [f u, f v, f w],
// and whether they are equal.
func FreeTheorem(r *Term) (lhs, rhs *ulc.Term, equal bool) {
    f, u, v, w := ulc.NVar("f"), ulc.NVar("u"), ulc.NVar("v"), ulc.NVar("w")
    l := list(u, v, w)
    l2 := list(app(f, u), app(f, v), app(f, w))
    left := app(Erase(defs["map"]), f, app(Erase(r), l))
    right := app(Erase(r), l2, Erase(defs["cons"]), Erase(defs["nil"]))
    lhs, rhs = nf(left), nf(right)
    return lhs, rhs, ulc.Equal(lhs, rhs)
}
```

コマンド `sysf -free` は 3 つの用語をテストします。 $r = \mathrm{rev}$ の場合、同じ 2 つの正規形式が出力されます。

```text
r = rev : ∀A.List A → List A
  map f (r l)    λc.λn.c(fw)(c(fv)(c(fu)n))
  r l′ cons nil  λc.λn.c(fw)(c(fv)(c(fu)n))
  equal true
```

::: figure fig:sysf-free-theorem {fig=f7-sysf-free-theorem width=1.0}
$r = \mathrm{rev}$ のリストの自由定理。上の行はリスト $[u, v, w]$ の $\mathrm{rev}\,[B]$、下の行は $[f\,u, f\,v, f\,w]$ の $\mathrm{rev}\,[C]$、垂直矢印は $\mathrm{map}\,f$ です。左上隅からの両方のパスにより、`sysf -free` が出力する正規形式の $[f\,w, f\,v, f\,u]$ が得られます。
:::

::: check chk:sysf-parametricity
1. $(f, g) \in [\![\forall X.X \to X \to X]\!]$ を条項 3 と条項 2 で詳しく説明します。
2. @thm:sysf-identity の証明で、変換時に $R$ が閉じられるのはなぜですか?
3. @prop:sysf-map は $r = \Lambda X.\lambda l{:}\mathrm{List}\,X.\mathrm{nil}\,[X]$ に対して何と言っていますか?
:::
