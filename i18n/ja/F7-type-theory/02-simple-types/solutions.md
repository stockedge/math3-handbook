---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:stlc-rules
1. $\Gamma = x : o, y : o \to o$では、
$$ \dfrac{\dfrac{\dfrac{\dfrac{}{\Gamma \vdash y : o \to o}\ \mathrm{var} \quad \dfrac{}{\Gamma \vdash x : o}\ \mathrm{var}}{\Gamma \vdash y x : o}\ {\to}\mathrm{E}}{x : o \vdash \lambda y{:}o \to o.y x : (o \to o) \to o}\ {\to}\mathrm{I}}{\vdash \lambda x{:}o.\lambda y{:}o \to o.y x : o \to (o \to o) \to o}\ {\to}\mathrm{I} $$
2. 2番目だけ。最初の場合、${\to}\mathrm{E}$ には $x : A \to o$ と $x : A$ が必要で、コンテキストにより $x$ に 1 つのタイプ $o \to o$ が与えられます。したがって、$A \to o = o \to o$、つまり $A = o$ と $A = o \to o$、つまり $o = o \to o$ になります。 2 番目には、$f : o \to o, x : o$ の $f x : o$ の導出 var、var、${\to}\mathrm{E}$、そして ${\to}\mathrm{I}$ があります。 3 番目では、内側の $\lambda x$ が本体の $x$ をバインドします。個別の変数を持つコンテキストに必要な $\lambda x{:}o.\lambda x'{:}o \to o.x'$ への名前変更後、本体の型は $o \to o$ になるため、用語の型は $o \to (o \to o) \to o$ ではなく $o \to (o \to o) \to o \to o$ になります。
3. $M = \lambda x{:}o \to o.x$。
:::

::: answer chk:stlc-properties
1. $\vdash \lambda x.\lambda y.x y(y x) : C$ にしましょう。 @prop:stlc-generation のパート 3 を 2 回使用すると、$x : A, y : B \vdash x y(y x) : D$ になります。パート 2 では $x y$ と $y x$ のタイプを示し、次にパート 2 で再度、パート 1 で $x y$ の $A = B \to E$ と $y x$ の $B = A \to F$、一部の $E$ と $F$ を示します。したがって、@prop:stlc-no-omega の証明のように、$A = (A \to F) \to E$ と $A$ はそれ自体の一部になります。そのようなタイプは存在しません。
2. 用語 $(\lambda x.x)(\lambda y.y)$ にも主な型 $\alpha \to \alpha$ があります。引数は $A \to A$ 型をとり、関数は $(A \to A) \to A \to A$ 型をとります。 2 つの項は同じタイプ (すべてのタイプ $A \to A$) を持っているため、このステップによってセットが大きくなるわけではありません。
3. $M = \lambda y.P$の場合。そこでは、$y \notin \operatorname{FV}(N)$ は @def:ulc-substitution による名前変更なしで $M[x := N] = \lambda y.P[x := N]$ を作成し、$y \notin \operatorname{dom}(\Gamma)$ は $\Gamma, y : C$ をコンテキストにし、$N$ は @prop:stlc-weakening によってその型を維持します。
:::

::: answer chk:stlc-inference
1. $x$ には $t_1$、$y$ には $t_2$、$y x$、$\tau = t_1 \to t_2 \to t_3$、$E = \{ t_2 = t_1 \to t_3 \}$ には $t_3$ が付いています。ステップ 5 では、$t_2$ に $t_1 \to t_3$ が設定され、プリンシパル タイプは $t_1 \to (t_1 \to t_3) \to t_3$ になり、名前が $\alpha \to (\alpha \to \beta) \to \beta$ に変更されます。
2. はい: $\alpha$ と $\beta$ には $o$ を入力します。いいえ: $\alpha \to \beta \to \alpha$ は $\alpha \to (\beta \to \alpha)$ であり、$(o \to o) \to (o \to o)$ と一致させるには $\alpha = o \to o$ と $\alpha = o$ が必要です。いいえ: 型のインスタンスには少なくともその型と同じ数のアトムが出現し、$\alpha \to \alpha$ には 3 つに対して 2 つのアトムが出現します。
3. ステップ 5、発生チェックで。方程式は $t_1 = t_2 \to t_3$、$t_2 = t_1 \to t_4$、$t_3 = t_4 \to t_5$ です。 1 つ目は $t_1$ に $t_2 \to t_3$ を置き、2 つ目は $t_2 = (t_2 \to t_3) \to t_4$ となり、両側に $t_2$ が配置されます。
:::

::: answer chk:stlc-weak
1. $N_{o \to o} = N \to N$ および $\delta(N) = 3$ 以降は、$\delta(o \to o \to o) = 3$、$\delta((o \to o) \to o) = 3$、および $\delta(N_{o \to o}) = 4$。
2. このステップでは、ケース 3 により、新しい redex である $(\lambda z{:}o.z)\,y$ が与えられます。本体 $x y$ にはサブターム $x\,y$ があり、$Q = \lambda z{:}o.z$ は抽象化です。その度数は$\delta(o \to o) = 2$であり、契約したredexの度数$\delta((o \to o) \to o) = 3$よりも小さい。
3. 最大次数の左端の Redex は、その引数に同じ次数の別の Redex を持つことができ、ステップでは変数が出現するたびにその Redex を 1 回コピーします。その後、$n$ という数字は上昇しますが、ペアは下降しません。 @exr:stlc-creation が例を示します。
:::

::: answer chk:stlc-tait
1. $N \in \mathrm{Red}_o = \mathrm{SN}$ にしましょう。 $(\lambda x.x) N$ を削減すると、$N$ 内にステップが作成され、おそらくルートで 1 回のステップが作成され、$N$ が削減されます。その後のステップは、$N$ の削減のステップです。 $N$ とそのリダクトは SN にあるため、$(\lambda x.x) N$ のすべてのリダクションは有限です。つまり、$(\lambda x.x) N \in \mathrm{Red}_o$、そして$\lambda x.x \in \mathrm{Red}_{o \to o}$です。
2. はい: $\lambda x.x x$ は正常なので、$\mathrm{SN} = \mathrm{Red}_o$ にあります。いいえ: $\lambda x.x x \in \mathrm{SN} = \mathrm{Red}_o$、および $(\lambda x.x x)(\lambda x.x x) = \Omega$ は SN にありません。
3. $A$ の CR1 は $N \in \mathrm{SN}$ を与えるため、$\nu(N)$ が存在します。 $A$ の CR2 は $N' \in \mathrm{Red}_A$ になります。
:::

::: answer chk:stlc-expressive
1. $\mathit{zero}\,\overline{0} \to_\beta \lambda f.\lambda x.\overline{0}\,(\lambda y.x)\,(f x) \to_\beta \lambda f.\lambda x.(\lambda x'.x')(f x) \to_\beta \lambda f.\lambda x.f x = \overline{1}$、$3$ ステップで、タイプは省略されています。そして $\mathit{zero}\,\overline{2} \to_\beta \lambda f.\lambda x.\overline{2}\,(\lambda y.x)\,(f x)$ は $\lambda f.\lambda x.(\lambda y.x)((\lambda y.x)(f x))$ に減り、さらに $\lambda f.\lambda x.x = \overline{0}$ に減ります。
2. $\lambda y.f x$ から $x$、$n$ 回適用されます。 $n = 0$ の場合、結果は $x$ となり、$n \ge 1$ の場合、結果は $f x$ になります。つまり、$0$ では $0$、他の場所では $1$ である関数、つまり拡張多項式 $\operatorname{ifzero}(n, 0, 1)$ です。
3. A numeral has two $\lambda$ at its root, and $\lambda f{:}o \to o.f$ has one. It is η-equal to $\overline{1} = \lambda f{:}o \to o.\lambda x{:}o.f x$, which η-reduces to it.
:::

## 演習

::: solution exr:stlc-first-types
1. With $\Gamma = x : o \to o, y : o$: var gives $\Gamma \vdash x : o \to o$ and $\Gamma \vdash y : o$, ${\to}\mathrm{E}$ gives $\Gamma \vdash x y : o$, and ${\to}\mathrm{I}$ twice gives the judgement.
2. $\Gamma = x : o, f : o \to o \to o$ の場合: var は $\Gamma \vdash f : o \to o \to o$ と $\Gamma \vdash x : o$ を与え、${\to}\mathrm{E}$ は $\Gamma \vdash f x : o \to o$ を与え、${\to}\mathrm{E}$ と $\Gamma \vdash x : o$ を再度実行すると $\Gamma \vdash f x x : o$ を与え、${\to}\mathrm{I}$ を 2 回実行すると判定が与えられます。
3. With $\Gamma = g : (o \to o) \to o$: var gives $\Gamma, z : o \vdash z : o$, and ${\to}\mathrm{I}$ gives $\Gamma \vdash \lambda z{:}o.z : o \to o$. Var gives $\Gamma \vdash g : (o \to o) \to o$, ${\to}\mathrm{E}$ gives $\Gamma \vdash g(\lambda z{:}o.z) : o$, and ${\to}\mathrm{I}$ gives the judgement.
4. 導出できません。 The last rule would be ${\to}\mathrm{I}$, from $x : o \to o \vdash x x : o$, and that would come from ${\to}\mathrm{E}$ with $x : A \to o$ and $x : A$. Part 1 of @prop:stlc-generation makes both types $o \to o$, so $A = o$ and then $A = o \to o$, which is impossible.コマンド `stlc` は `(→E) x needs an argument of type o, but x has type o → o` を出力します。
:::

::: solution exr:stlc-typable
1. $\alpha \to (\alpha \to \beta) \to \beta$。
2. $((\alpha \to \alpha) \to \beta) \to \beta$。
3. $(\alpha \to \alpha \to \beta) \to \alpha \to \beta$: both arguments of $x$ are $y$, so they have one type.
4. タイプなし: サブターム $z z$ には何もありません (@prop:stlc-no-omega)。 @alg:stlc-infer fails at the occurs check, at the equation $t_3 = t_3 \to t_4$ of $z z$.そのリダクト $\lambda y.y$ のタイプは $\alpha \to \alpha$ です。
5. $\alpha \to \beta \to \beta$。

The command `stlc -infer` prints these types and the failure.
:::

::: solution exr:stlc-twice
1. $\overline{0} : \alpha \to \beta \to \beta$、$\overline{1} : (\alpha \to \beta) \to \alpha \to \beta$、$\overline{2}$、$\overline{3}$ は両方とも $(\alpha \to \alpha) \to \alpha \to \alpha$ を持ちます。 $\overline{1}$ では、関数 $f$ が 1 回適用されるため、値の型と引数の型を結び付けるものはありません。 $\overline{2}$ では、$f$ の値が再び $f$ の引数となり、$f(f x)$ の式により 2 つのタイプが等しくなります。
2. $\mathit{twice}\,\mathit{twice}$ の主なタイプは $(\alpha \to \alpha) \to \alpha \to \alpha$ です。その派生では、@sec:stlc-weak の $2_{o \to o}\,2_o$ と同様に、2 番目のコピーはタイプ $N_\alpha = (\alpha \to \alpha) \to \alpha \to \alpha$ を持ち、最初のコピーはタイプ $N_{\alpha \to \alpha} = ((\alpha \to \alpha) \to \alpha \to \alpha) \to (\alpha \to \alpha) \to \alpha \to \alpha$ を持ちます。カリーのスタイルでは、1 つの用語が両方のタイプを取ることができます。教会のスタイルでは、2 つのコピーは異なる用語です。
:::

::: solution exr:stlc-church-s
$S_{A,B,C} = \lambda x{:}A \to B \to C.\lambda y{:}A \to B.\lambda z{:}A.x z(y z)$ のタイプは $(A \to B \to C) \to (A \to B) \to A \to C$ で、$K_{A,B} = \lambda x{:}A.\lambda y{:}B.x$ のタイプは $A \to B \to A$ です。 $S K K : A \to A$ の場合は、$C = A$ を使用します。最初の $K$ のタイプは $A \to B \to A$ で、2 番目のタイプは $A \to B$ である必要があるため、$B$ は 2 番目の $K$ ($K_{A,B'}$) の矢印 $B' \to A$ である必要があります。それで
$$ S_{A,\,B' \to A,\,A}\;K_{A,\,B' \to A}\;K_{A,\,B'} : A \to A $$
すべてのタイプ $B'$。 $A = B' = o$ の場合、コマンド `go run ./F7/stlc/cmd/stlc '(λx:o->(o->o)->o.λy:o->o->o.λz:o.xz(yz))(λx:o.λy:o->o.x)(λx:o.λy:o.x)'` は、最初の行である結論が `: o → o` で終わる導出を出力します。
:::

::: solution exr:stlc-expansion
1. $(\lambda x.\lambda y.y)(\lambda z.z z) \to_\beta \lambda y.y$、タイプ $\alpha \to \alpha$。この用語にはサブ用語 $z z$ があるため、@prop:stlc-no-omega による型はありません。
2. リダクト $(\lambda x.x)(\lambda x.x)$ のタイプは $\alpha \to \alpha$ で、2 つのコピーは $(\alpha \to \alpha) \to \alpha \to \alpha$ と $\alpha \to \alpha$ にあります。この用語にはサブ用語 $i\,i$ があるため、型はありません。ステップの前では、2 つのコピーは 1 つの型を持つ 1 つの引数です。
3. $P$ での帰納により、すべての $\Gamma$ および $B$ を一度に対象にします。 $P = x$ の場合、$\Gamma \vdash Q : B$、つまり $B = A$ と @prop:stlc-unique-type、var により $\Gamma, x : A \vdash x : A$ が得られます。 $P = y \ne x$の場合、弱体化すると$\Gamma, x : A \vdash y : B$になります。 $P = P_1 P_2$ または $P = \lambda y{:}C.P_1$ の場合、$y$ の名前が $x$ および $\operatorname{dom}(\Gamma)$ から変更され、@prop:stlc-generation のパート 2 と 3 は $P[x := Q]$ の派生を分解します。帰納仮説 (2 番目のケースでは $Q$ が $\Gamma, y : C$ に弱まる) は、$x : A$ とのコンテキストで $P$ の部分に対して同じ判断を与えます。ルール ${\to}\mathrm{E}$ または ${\to}\mathrm{I}$ によってこれらがまとめられます。次に、${\to}\mathrm{I}$ と ${\to}\mathrm{E}$ は $\Gamma \vdash (\lambda x{:}A.P) Q : B$ になります。 $P = x$ が @prop:stlc-unique-type を使用するケースは、Curry のスタイルで失敗します。そこでパート 1 と 2 が逃げます。
:::

::: solution exr:stlc-skk
$S$ の $x$、$y$、および $z$ の変数は、$t_1$、$t_2$、および $t_3$ であり、その 3 つのアプリケーションは、$t_4$、$t_5$、および $t_6$ を取得します。最初の $K$ には $t_7$ と $t_8$ が含まれ、アプリケーション $S K$ には $t_9$ が含まれ、2 番目の $K$ には $t_{10}$ と $t_{11}$ が含まれ、用語全体は $t_{12}$ になります。方程式は次のとおりです。
$$ \begin{gathered} t_1 = t_3 \to t_4, \quad t_2 = t_3 \to t_5, \quad t_4 = t_5 \to t_6, \\ t_1 \to t_2 \to t_3 \to t_6 = (t_7 \to t_8 \to t_7) \to t_9, \quad t_9 = (t_{10} \to t_{11} \to t_{10}) \to t_{12}. \end{gathered} $$
コマンド `go run ./F7/stlc/cmd/stlc -infer '(λx.λy.λz.xz(yz))(λx.λy.x)(λx.λy.x)'` は、それらと統合の $15$ ステップを出力し、`type α → α` で終わります。途中で、$t_9$ のタイプである $(t_7 \to t_8) \to t_7 \to t_7$、$S K$ のタイプ、次に $t_7$ の場合の $t_{10}$、$t_8$ の場合の $t_{11} \to t_{10}$、および $t_{12}$ の場合の $t_{10} \to t_{10}$ が配置されます。用語全体のタイプは $\tau(M) = t_{12}$ であるため、$t_{10} \to t_{10}$ となり、コマンドは `α → α` として出力します。したがって、$A = t_{10}$ および $B' = t_{11}$ を備えた @exr:stlc-church-s のように、最初の $K$ はタイプ $t_{10} \to (t_{11} \to t_{10}) \to t_{10}$ で使用され、2 つ目は $t_{10} \to t_{11} \to t_{10}$ で使用されます。
:::

::: solution exr:stlc-weak-trace
どちらの redexe にもタイプ $(o \to o) \to o \to o$ の関数があるため、どちらも次数 $3$ を持ちます。つまり、関数が $\lambda x{:}o \to o.\lambda y{:}o.x(x y)$ であるルートと、パス `a` にある引数 $(\lambda z{:}o \to o.z)(\lambda w{:}o.w)$ です。コマンド `stlc -weak` が出力する

```text
0   (3,2)  contract degree 3 at "a"  (λx.λy.x(xy))((λz.z)(λw.w))
1   (3,1)  contract degree 3 at ""  (λx.λy.x(xy))(λw.w)
2   (2,2)  contract degree 2 at "ba"  λy.(λw.w)((λw.w)y)
3   (2,1)  contract degree 2 at "b"  λy.(λw.w)y
4   (0,0)  normal  λy.y
```

`a` の redex はルートの右側から始まり、最初に縮小されます。ルートのステップでは、$x$ が関数の場所に 2 回あるため、@lem:stlc-created のケース 3 によって、次数 $2$ の 2 つのリデックスが作成されます。通常の形式は、$4$ ステップ後の $\lambda y{:}o.y$ です。ルートが最初に短縮される場合、結果は $\lambda y{:}o.((\lambda z.z)(\lambda w.w))(((\lambda z.z)(\lambda w.w))\,y)$ となり、次数 $3$ の redex のコピーが 2 つあるため、ペアは $(3, 2)$ のままになり、ダウンしません。
:::

::: solution exr:stlc-closed-normal
@lem:stlc-closed-normal の証明と同様、引数に適用される抽象化はリデックスであるため、通常の用語は抽象化、またはコンテキスト内に $m \ge 0$ および $y$ を含む $y\,Q_1 \cdots Q_m$ です。各パートでは、これまでにバインドされた変数の型は $o$ ですが、左の型が $o$ の場合、最後にバインドされるパート 2 と 3 の $f$ を除きます。したがって、左側の型は矢印型ですが、用語 $y\,Q_1 \cdots Q_m$ は型 $o$ を持ち、用語は抽象化されます。これが、各用語がそのタイプの上部にある矢印ごとに 1 つの λ で始まる理由です。

1. この用語は、$x : o, y : o$ のタイプ $o$ の $Q$ 通常の $\lambda x{:}o.\lambda y{:}o.Q$ です。 $Q$ のヘッドのタイプは $o$ なので、$m = 0$、$Q$ は $x$ または $y$ になります。用語は $\lambda x{:}o.\lambda y{:}o.x$ および $\lambda x{:}o.\lambda y{:}o.y$ です。
2. この用語は、$f : o \to o$ のタイプ $o$ の $Q$ を含む $\lambda f{:}o \to o.Q$ です。次に、同じコンテキストで $o$ タイプの $Q = f\,Q_1$ と $Q_1$ を組み合わせます。そのような最短の $Q$ は、より短いものになります。したがって、何もありません。第 3 章では、これを $(o \to o) \to o$ には証拠がないという事実として読み取っています。
3. この用語は、$x : o, f : o \to o$ のタイプ $o$ の $Q$ を含む $\lambda x{:}o.\lambda f{:}o \to o.Q$、つまり $Q = x$ または $Q = f\,Q_1$、および $Q = f^n x$ です。項は $n \ge 0$ の $\lambda x{:}o.\lambda f{:}o \to o.f^n x$ であり、数値とその引数の順序が逆です。
:::

::: solution exr:stlc-infer-combinators
$C$ の場合、$x, y, z$ の場合は $t_1, t_2, t_3$、$x z$ および $x z y$ の場合は $t_4, t_5$、式は $t_1 = t_3 \to t_4$ および $t_4 = t_2 \to t_5$、タイプは $(t_3 \to t_2 \to t_5) \to t_2 \to t_3 \to t_5$ です。 $B$ の場合、$y z$ の場合は $t_4$、$x(y z)$ の場合は $t_5$ とすると、$t_2 = t_3 \to t_4$ および $t_1 = t_4 \to t_5$ になります。コマンドは出力します

|用語 |プリンシパルのタイプ |
| --- | --- |
| $S K$ | $(\alpha \to \beta) \to \alpha \to \alpha$ |
| $K I$ | $\alpha \to \beta \to \beta$ |
| $C$ | $(\alpha \to \beta \to \gamma) \to \beta \to \alpha \to \gamma$ |
| $B$ | $(\alpha \to \beta) \to (\gamma \to \alpha) \to \gamma \to \beta$ |
| $\lambda x.\lambda y.x(\lambda z.y)$ | $((\alpha \to \beta) \to \gamma) \to \beta \to \gamma$ |

$S K$ のタイプは、$K I$ のタイプのインスタンスであり、$\alpha$ の場合は $\alpha \to \beta$、$\beta$ の場合は $\alpha$ になります。どちらの項も 2 番目の引数を返す項に縮小されますが、$S K$ は最初の引数を 2 番目の引数に適用するため、さらに多くの引数を要求します。他の型は他の型のインスタンスではありません。インスタンスには少なくとも同数のアトムが出現するため、より少ないか、またはより多くのアトムを含むタイプのみがより一般的になります。最後の 3 つのそれぞれを $\alpha \to \beta \to \beta$ または $(\alpha \to \beta) \to \alpha \to \alpha$ と照合すると、1 つの変数が 2 つの異なるタイプに等しいことが求められます。最後の 3 つのうち、$C$ と $B$ のタイプには、それぞれ原子が 6 回出現します。したがって、一方が他方のインスタンスになるのは、置換によって各変数にアトムが配置され、形状が維持され、それらの形状が異なる場合に限られます。 $\lambda x.\lambda y.x(\lambda z.y)$ のタイプには 5 つあるため、他の 2 つのタイプよりも一般的なタイプの唯一の候補です。その最初の引数の型は $(\alpha \to \beta) \to \gamma$ で、$C$ と $B$ の最初の引数の型は変数 $\alpha \to \beta \to \gamma$ と $\alpha \to \beta$ で始まります。置換では、矢印 $\alpha \to \beta$ をその変数と等しくする必要がありますが、そのような置換はありません。
:::

::: solution exr:stlc-tower-count
コマンドは、@sec:stlc-weakと同様に$2_o$、$3_o$のタイプ$(o \to o) \to o \to o$を`N`としたものは、`stlc -weak '(λf:N.λx:o->o.f(fx))(λf:o->o.λx:o.f(f(fx)))'`などとなります。彼らは与えます

|用語 |ステップ |最初のペア |標準形 |
| --- | --- | --- | --- |
| $2_{o \to o}\,3_o$ | $6$ | | |
| $3_{o \to o}\,2_o$ | $10$ | | |
| $3_{o \to o}\,3_o$ | $16$ | | |

および $3^2 = 9$、$2^3 = 8$、および $3^3 = 27$。最初のステップでは、最初の数値に $f$ が出現するのと同じ数の $3$ 度のリデックスを作成します。次に、次数 $2$ のラウンドには、$3$、$6$、および $12$ ステップがあります。項 $3_{o \to o}\,2_o$ の値は $2_{o \to o}\,3_o$ よりも小さくなりますが、その減少は長くなります。
:::

::: solution exr:stlc-lean-numerals
以下のファイルはLean 4で確認しました。

```lean
def Num (α : Type) := (α → α) → α → α

def num {α : Type} : Nat → Num α
  | 0 => fun _ x => x
  | n + 1 => fun f x => f (num n f x)

def two {α : Type} : Num α := fun f x => f (f x)
def four {α : Type} : Num α := fun f x => f (f (f (f x)))

example : two (α := Nat → Nat) two = (four : Num Nat) := rfl
example : (two : Num Nat) = num 2 := rfl

def pow {α : Type} (m : Num (α → α)) (n : Num α) : Num α := m n

example : pow (num 3) (num 2) = (num 8 : Num Nat) := rfl
example : pow (num 2) (num 3) = (num 9 : Num Nat) := rfl

def toNat (n : Num Nat) : Nat := n Nat.succ 0

example : toNat (pow (num 3) (num 3)) = 27 := rfl

#reduce two (α := Nat → Nat) two
```

最後の行には、`fun x x_1 => x (x (x (x x_1)))`、つまり数字の $4$ が出力されます。関数 `pow` は、@sec:stlc-weak の $2_{o \to o}\,2_o$ と同様に、2 つのタイプの数値から $n^m$ を計算します。 @sec:stlc-expressive は、1 つの型でこれを行う項がないことを示しています。用語 `two (α := Nat) two` ではエラーが発生します。引数 `two` の型は `Num ?m.1` ですが、最初の `two` は型 `Nat → Nat` の引数を予期しています。これは、$2_o\,2_o$ にはタイプがないという事実です。1 つのタイプでは、数値を数値に適用することはできません。
:::

::: solution exr:stlc-strengthening
$\Gamma \vdash M : A$ の導出に関する帰納法により、すべての $\Gamma$ および $A$ を一度に実行します。 var の場合、$\Gamma'$ は $x : A$ です。 ${\to}\mathrm{E}$ の場合、$M = P Q$ では、帰納仮説により、自由変数を含む $\Gamma$ の部分に $P$ および $Q$ が入力されます。 $\operatorname{FV}(P Q) = \operatorname{FV}(P) \cup \operatorname{FV}(Q)$ 以降、両方の部分が $\Gamma'$ に含まれているため、@prop:stlc-weakening と ${\to}\mathrm{E}$ の部分 2 は $\Gamma' \vdash P Q : A$ になります。 ${\to}\mathrm{I}$ の場合、$M = \lambda x.P$、$A = B \to C$、および $x \notin \operatorname{dom}(\Gamma)$ では、$\operatorname{FV}(P) \subseteq \operatorname{FV}(\lambda x.P) \cup \{ x \}$ 以降、帰納仮説により、$\Gamma', x : B$ に含まれる $\Gamma, x : B$ の一部に $P$ が入力されます。パート 2 と ${\to}\mathrm{I}$ は $\Gamma' \vdash \lambda x.P : B \to C$ になります。
:::

::: solution exr:stlc-unify-size
1. $y, f$ の場合は $t_1, t_2$、$f y$ および $f y y$ の場合は $t_3, t_4$ であるため、式は $t_2 = t_1 \to t_3$ および $t_3 = t_1 \to t_4$ となり、タイプは $t_1 \to (t_1 \to t_1 \to t_4) \to t_4$、つまり $\alpha \to (\alpha \to \alpha \to \beta) \to \beta$ になります。 $D$ という用語には、$2$ 抽象化、$2$ アプリケーション、および $3$ 変数があるため、そのサイズは $7$ です。 $M_k$ という用語には、$D$、$k$ アプリケーションの $\lambda x$、$k$ コピーと変数 $x$ が含まれるため、そのサイズは $1 + 7k + k + 1 = 8k + 2$ になります。
2. $A_0 = \alpha$ および $A_{j + 1} = (A_j \to A_j \to \gamma_{j + 1}) \to \gamma_{j + 1}$ とし、新しい変数 $\gamma_j$ を使用します。 $D$ のコピーは、独自の $t$ および $t'$ を備えたタイプ $t \to (t \to t \to t') \to t'$ を有するため、タイプ $A_j$ の用語に適用されると、タイプ $A_{j + 1}$ になります。したがって、$M_k$ の主要なタイプは $\alpha \to A_k$ です。 $A_j$ の原子の数 $a_j$ は $a_0 = 1$ と $a_{j + 1} = 2 a_j + 2$ を満たすため、$a_k = 3 \cdot 2^k - 2$ となり、$M_k$ の型には、項のサイズ $8k + 2$ に対して $3 \cdot 2^k - 1$ の原子が含まれます。均等な部分を共有するグラフとして、$k$ では線形のサイズを持つタイプです。
3. コマンド `stlc -infer` は、$M_1$ の場合は $\alpha \to (\alpha \to \alpha \to \beta) \to \beta$、$M_2$ の場合は $\alpha \to (((\alpha \to \alpha \to \beta) \to \beta) \to ((\alpha \to \alpha \to \beta) \to \beta) \to \gamma) \to \gamma$、$M_3$ の場合は $23$ 原子を含むタイプを与えます。これは、$k = 1, 2, 3$ の式に示されているとおりです: $5$、$11$、および $23$。
:::

::: solution exr:stlc-creation
1. $M$ には 2 つの Redexe があり、両方ともタイプ $N$ の関数を持つため、次数 $3$ は両方ともパス `b` の $3_o(2_o\,x)$ とパス `ba` の $2_o\,x$ になります。ペアは$(3, 2)$です。
2. 一番左は`b`にあります。これを縮小すると、$3$ 度の redex $2_o\,x$ の 3 つのコピーを含む $\lambda x{:}o \to o.\lambda y{:}o.(2_o\,x)((2_o\,x)((2_o\,x)\,y))$ が得られます。ペアは$(3, 3)$です。
3. $R$ を、最大次数である $d$ のリデックスとし、その中に次数 $d$ のリデックスを持たないものとします。次数 $d$ の他のリデックスは $R$ の外側にあるか、$R$ を含んでいるため、それぞれに次数 $d$ の残差が 1 つあります。 $R$ 内のリデックスの残差は $d$ よりも低い次数を持ち、@lem:stlc-created までに作成されたリデックスも同様になります。したがって、$n$ は 1 つ減少しますが、@thm:stlc-weak-normalization の残りの証明は変更されません。 $R = (\lambda x.P) Q$ 内の Redex は、$R$ の最初のシンボルの右側から始まります。したがって、$R$ が最も右から始まる次数 $d$ のリデックスである場合、その中には次数 $d$ のリデックスはありません。
:::

::: solution exr:stlc-products
1. それぞれの新しい形式は 1 つのルールの結論であるため、生成は拡張されます。$\Gamma \vdash \operatorname{fst} \langle M, N \rangle : A$ から $\Gamma \vdash \langle M, N \rangle : A \times B$、次に $\Gamma \vdash M : A$ が与えられます。これは、主語削減の新しいケースです。 $\operatorname{snd}$ の場合も同様で、ペアまたは射影内のステップは帰納法仮説を使用します。
2. CR1: $M$ を無限に縮小すると、$\operatorname{fst} M \in \mathrm{Red}_A \subseteq \mathrm{SN}$ の 1 つが得られます。 CR2: $M \to M'$ の場合は $\operatorname{fst} M \to \operatorname{fst} M'$、$A$ の場合は CR2 が適用されます。 CR3: $M$ がニュートラルの場合、それはペアではないため、$\operatorname{fst} M$ の 1 ステップ削減は、$\operatorname{fst} M'$ と $M \to M'$ の項になります。それらは $\mathrm{Red}_A$ にあり、$A$ の CR3 は $\operatorname{fst} M \in \mathrm{Red}_A$ になります。 $\operatorname{snd}$も同様です。抽象概念でもペアでもない用語の適用は根本的な冗長性ではないため、古い証明は依然として有効です。
3. CR3 による $\operatorname{fst} \langle M, N \rangle \in \mathrm{Red}_A$ と $\nu(M) + \nu(N)$ の帰納法を表示します。その 1 ステップの縮小は $M$ と、項 $\operatorname{fst} \langle M', N \rangle$ および $\operatorname{fst} \langle M, N' \rangle$ です。 $\operatorname{snd}$でも同様です。これにより、@thm:stlc-tait の ${\times}\mathrm{I}$ のケースが得られ、$\mathrm{Red}_{A \times B}$ の定義により、${\times}\mathrm{E}_1$ および ${\times}\mathrm{E}_2$ のケースが得られ、前と同様に、@thm:stlc-strong-normalization が続きます。
:::

::: solution exr:stlc-extended
タイプを省略すると、$\mathit{add}\,\overline{m}\,\overline{n} \twoheadrightarrow_\beta \lambda f.\lambda x.f^m(f^n x) = \overline{m + n}$ と $\mathit{mul}\,\overline{m}\,\overline{n} \twoheadrightarrow_\beta \lambda f.\lambda x.(\lambda x.f^n x)^m x \twoheadrightarrow_\beta \overline{m n}$ になります。 $\mathit{zero}\,\overline{n}$ という用語は、$n = 0$ の場合は $\overline{1}$、それ以外の場合は $\overline{0}$ であり、$\mathit{nz}\,\overline{n}$ はその逆 (@chk:stlc-expressive) です。

$\lambda n_1{:}N \cdots \lambda n_k{:}N$の場合は$\lambda \vec{n}$と書きます。ルールの帰納法により、各拡張多項式 $f$ には、それを定義する項 $F$ があります。定数は $\lambda \vec{n}.\overline{0}$ および $\lambda \vec{n}.\overline{1}$ で、投影は $\lambda \vec{n}.n_i$ です。 $F$ と $G$ が $f$ と $g$ を定義する場合、$=_\beta$ は合同であり、同様に $\mathit{mul}$ は $f \cdot g$ を与えるため、$\lambda \vec{n}.\mathit{add}\,(F \vec{n})\,(G \vec{n})$ は $f + g$ を定義します。ルール 3 の場合、$\operatorname{ifzero}(f, g, h) = \mathit{zero}(f) \cdot g + \mathit{nz}(f) \cdot h$、および用語 $\lambda \vec{n}.\mathit{add}\,(\mathit{mul}\,(\mathit{zero}\,(F \vec{n}))\,(G \vec{n}))\,(\mathit{mul}\,(\mathit{nz}\,(F \vec{n}))\,(H \vec{n}))$ がそれを定義します。これらの各用語のタイプは $N \to \cdots \to N \to N$ です。
:::

::: solution exr:stlc-tait1967
CR1 から CR3 は、アトムと同様に $\mathbb{N}$ に対して、また以前と同様に矢印に対しても当てはまります。これは、新しい中立項が抽象化ではないためです。$N$ に適用される中立 $M$ は、ルートでの redex を作成しません。 $n \in \mathrm{SN}$ の用語 $0$ および $S\,n$ は、$\mathrm{SN} = \mathrm{Red}_{\mathbb{N}}$ にあります。

各項には有限数の 1 ステップ リダクションがあり、$n$ からのリダクションのツリーには無限のパスがないため、項 $n \in \mathrm{SN}$ には有限の多くのリダクトがあり、したがってケーニッヒの補題によりツリーは有限になります。このようなタイプ $\mathbb{N}$ の $n$ の場合、$\ell(n)$ を、$n$ のリダクションの先頭にある $S$ の最大数とする。 $n \to n'$ の場合、$n'$ の削減は $n$ の削減になるため、$\ell(n') \le \ell(n)$ になります。 $n = S\,m$ の場合、$m \to^* m'$ は $S\,m \to^* S\,m'$ となるため、$\ell(m) < \ell(n)$ になります。これには合流する必要はありません。辞書順に $(\ell(n), \nu(a) + \nu(g) + \nu(n))$ のペアに対する帰納法によって $R_A\,a\,g\,n \in \mathrm{Red}_A$ を証明します。この用語は中立であるため、CR3 によって、その 1 段階の削減が $\mathrm{Red}_A$ にあることを示すだけで十分です。 $a$、$g$、または $n$ 内のステップでは、3 つの項が CR2 で約定可能な状態が維持され、$\ell(n)$ は増加せず、合計が減少するため、仮説が適用されます。 $n = 0$ の場合、ルートのステップは $a \in \mathrm{Red}_A$ になります。 $n = S\,m$ の場合、ルートのステップは $g\,m\,(R_A\,a\,g\,m)$ になります。ここでは $m \in \mathrm{SN}$ と $\ell(m) < \ell(n)$ であるため、仮説により $R_A\,a\,g\,m \in \mathrm{Red}_A$ が得られます。次に$g\,m \in \mathrm{Red}_{A \to A}$と$g\,m\,(R_A\,a\,g\,m) \in \mathrm{Red}_A$。ここでは最初のコンポーネント $\nu(m) = \nu(S\,m)$ が必要なので、合計は $R_A\,a\,g\,(S\,m)$ から $R_A\,a\,g\,m$ に下がりません。

@thm:stlc-tait の証明には、さらに 3 つのケース、$0$、$S\,n$、$R_A\,a\,g\,n$ が追加されます。それぞれ、帰納仮説と上記の事実から得られ、@thm:stlc-strong-normalization は前と同様になります。ジラールの説明は、[@girard1989, Chapter 7]という形式でシステムTが強力に正規化されていることを証明している。
:::

::: solution exr:stlc-milner
1. $\Gamma = i : \forall \alpha.\alpha \to \alpha$ の場合、var は $i$ に 2 つのインスタンス $(\alpha \to \alpha) \to \alpha \to \alpha$ および $\alpha \to \alpha$ を与え、${\to}\mathrm{E}$ は $\Gamma \vdash i\,i : \alpha \to \alpha$ を与えます。 $\vdash \lambda x.x : \alpha \to \alpha$ と $\alpha$ は空のコンテキストでは自由ではないため、ルール let は $\vdash \operatorname{let} i = \lambda x.x \operatorname{in} i\,i : \alpha \to \alpha$ を与えます。
2. $A$ を $N$ および $\sigma = \forall \vec{\alpha}.A$ の主タイプとします。 let 項の型が $B$ の場合、$x$ に対して var を使用するたびに、$N$ 型のインスタンス、つまり $N$ 型が得られます。 $N$ の派生を各場所に置くと、$\vdash M[x := N] : B$ が得られます。逆に、$\vdash N : A'$ と $\vdash M[x := N] : B$ の場合、$N$ の各コピーは $A$ のインスタンスである型を持ち、@exr:stlc-expansion のパート 3 のようにコピーを $x$ に置き換えると、$x : \sigma \vdash M : B$ になります。その後、ルールレットが判断を下します。仮説 $\vdash N : A'$ は、$M$ で $x$ が発生しない場合に必要です。
3. 変数の場合、W はそのスキームの新しいインスタンスを取得します。 $\lambda x$ およびアプリケーションの場合、@alg:stlc-infer として動作しますが、一度に統合されます。 $\operatorname{let} x = N \operatorname{in} M$ の場合、$N$ の置換 $s_1$ と型 $A$ を見つけ、$s_1(\Gamma)$ で自由ではない $A$ の変数を一般化し、$s_1(\Gamma), x : \forall \vec{\alpha}.A$ で $M$ を続行します。
:::
