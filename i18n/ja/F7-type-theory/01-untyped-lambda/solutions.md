---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:ulc-rules
1. 関数は$\lambda x.\, 2x + 1$です。 $4$ に適用すると $(\lambda x.\, 2x + 1)\, 4$ となり、β のステップにより $2 \cdot 4 + 1$ が得られ、演算が完了すると $9$ になります。
2. $\lambda x.\, \lambda y.\, \lambda z.\, x + y z$。
3. 1 つのステップで、$5$ から引数を減算する関数 $\lambda y.\, 5 - y$ が得られます。
:::

::: answer chk:ulc-terms
1. $(\lambda x.(\lambda y.((x y) x)))$。そのツリーには 2 つの $\lambda$ ノード、2 つのアプリケーション ノード、および 3 つのリーフがあるため、そのサイズは $7$ です。
2. $\{ y, z \}$。最初の $y$ は無料です。 $\lambda y.y z$ の $y$ はバインドされています。 $z$ は無料です。 $x$ はバインドされています。
3. いいえ: 自由変数は $\{ y \}$ と $\{ x \}$ で、α に相当する項は同じ自由変数 (@prop:ulc-alpha) を持ちます。はい: どちらの用語でも、内部の $\lambda$ は最後の変数をバインドし、両方とも $\lambda.\lambda.0$ に変換されます。
:::

::: answer chk:ulc-substitution
1. $z$ は $z w$ では無料であるため、第 5 条が適用されます。 $x$ ではなく、$\{ x, z, w \}$ にもない $z', z'', \dots$ の最初のものは $z'$ であるため、結果は $\lambda z'.z w z'$ になります。
2. $y(\lambda x.x)$。最初の $x$ は無料で置き換えられます。 2 番目はバインドされており、条項 3 は $\lambda x$ で停止します。
3. 第 3 条、$x \notin \operatorname{FV}(y)$ 以降。結果は$\lambda y.y$です。
:::

::: answer chk:ulc-de-bruijn
1. $\lambda.\lambda.0\,1$と$\lambda.\lambda.1\,(1\,0)$。
2. $\lambda x.\lambda y.y(x y)$。
3. $\lambda$ では、カットオフは $2$ であるため、$0$ と $1$ はそのままとなり、$2$ は $4$ になり、結果は $\lambda.0\,1\,4$ になります。
:::

::: answer chk:ulc-beta-eta
1. $(\lambda x.\lambda y.y x)\,a\,(\lambda z.z) \to_\beta (\lambda y.y a)(\lambda z.z) \to_\beta (\lambda z.z)a \to_\beta a$。
2. はい: $M = \lambda y.y$ および $x \notin \operatorname{FV}(M)$ を含む $\lambda x.M x$ であり、その契約は $\lambda y.y$ です。その中の β ステップも同じ項を与えます。いいえ: $\lambda x.f x x$ には $M = f x$ が必要ですが、$f x$ では $x$ は無料です。
3. $K I \Omega \to_\beta (\lambda y.\lambda x.x)\,\Omega \to_\beta \lambda x.x$ 以来、弱い正規化が行われています。 $\Omega$ を短縮すると再び $K I \Omega$ が永遠に与えられるため、これは強力な正規化ではありません。
:::

::: answer chk:ulc-confluence
1. この用語には、ルートと $(\lambda z.z)w$ という 2 つのリデックスがあります。その並列リダクションは、用語自体、$(\lambda x.y)w$ および $y$ です。ルート ステップで引数が削除されるため、両方の Redexes を短縮すると $y$ も得られます。完全な開発は $y[x := w] = y$ です。
2. いいえ。$\lambda x.f x$ という用語には、$f$ までの 1 つの η ステップがあります。 $M \to_\eta N_1$ と $M \to_\eta N_2$ と $N_1 = N_2 = f$ のように、この手順を 2 回実行します。 $f$ という用語にはステップがないため、$P$ に $f \to_\eta P$ はありません。
3. $\Omega$ が示すように、用語には正規形はありません。この命題は、正規形の数は $0$ または $1$ であるとしています。
:::

::: answer chk:ulc-strategies
1. $K I \Omega \to_\beta (\lambda y.\lambda x.x)\,\Omega \to_\beta \lambda x.x$は通常の順序です。 $K I$ が最も左の最も内側の Redex であるため、適用順序も最初のステップを実行し、次に $\Omega$ をそれ自体に永久に縮小します。
2. $(\lambda z.z)w((\lambda y.y)((\lambda z.z)w))$、次に $w((\lambda y.y)((\lambda z.z)w))$、次に $w((\lambda z.z)w)$、次に $w w$。
3. はい: これは λ 抽象化ですが、内部に redex があります。いいえ: $(\lambda y.y)(\lambda x.x)$ は先頭の redex であり、λ 抽象化でも用語に適用される変数でもありません。
:::

## 演習

::: solution exr:ulc-free-variables
1. $\lambda x.((x y)(\lambda y.(y x)))$。両方の $x$ は $\lambda x$ によってバインドされます。最初の $y$ は無料で、2 番目は $\lambda y$ によってバインドされます。 $\operatorname{FV} = \{ y \}$、サイズは$9$です。
2. $((\lambda x.(x x))(\lambda y.(y z)))\,x$。 $\lambda x.x x$ 内の 2 つの $x$ はバインドされており、$y$ はバインドされており、$z$ と最後の $x$ はフリーです。 $\operatorname{FV} = \{ x, z \}$、サイズは$11$です。
3. $(x(\lambda x.(\lambda y.(x z))))\,y$。最初の $x$ は無料で、2 番目は $\lambda x$ によってバインドされます。 $\lambda y$ はオカレンスをバインドせず、$z$ はフリーで、最後の $y$ は $\lambda y$ の本体内にないためフリーです。 $\operatorname{FV} = \{ x, y, z \}$、サイズは$9$です。
4. $\lambda x.(\lambda y.(y(\lambda z.(z x))))$。すべての出現はバインドされているため、用語は閉じられており、そのサイズは $8$ です。

4学期のみ閉校となります。
:::

::: solution exr:ulc-reduce-k
$(\lambda x.\lambda y.x)a b \to_\beta (\lambda y.a)b \to_\beta a$、および$(\lambda x.\lambda y.y)a b \to_\beta (\lambda y.y)b \to_\beta b$。したがって、$K$ を 2 つの引数に適用すると、最初の引数が得られます。通常の順序では、
$$ S K K a \to_\beta (\lambda y.\lambda z.K z(y z))K a \to_\beta (\lambda z.K z(K z))a \to_\beta K a(K a) \to_\beta (\lambda y.a)(K a) \to_\beta a, $$
$5$ステップで。 $a$ は任意の変数であるため、$S K K$ は ID $I$ として動作し、実際には $S K K \twoheadrightarrow_\beta \lambda z.z$ (@sec:ulc-strategies のテーブルの行 5) として動作します。
:::

::: solution exr:ulc-indices
1. $\lambda.\lambda.1\,(\lambda.0\,1)$、次に $\lambda.(\lambda.0\,1)\,(\lambda.1\,0)$、$Y$ は $\lambda.(\lambda.1\,(0\,0))\,(\lambda.1\,(0\,0))$ になります。
2. $\lambda x.\lambda y.y(\lambda z.x y z)$ と $(\lambda x.x x)(\lambda x.\lambda y.x)$、つまり $\omega K$。他の名前では α と同等の答えが得られます。パッケージには最初の用語として $\lambda x.\lambda x'.x'(\lambda x''.x x' x'')$ が印刷されます。
:::

::: solution exr:ulc-alpha
1. はい。 @def:ulc-alpha では、左側の $x$ と $y$、右側の $y$ と $x$ の名前を新しい変数 $u$ と $v$ に変更します。両方のボディは $u v(\lambda z.z)$ と $u v(\lambda x.x)$ になり、α に相当します。どちらの用語も $\lambda.\lambda.1\,0\,(\lambda.0)$ に変換されます。
2. いいえ。自由変数は $\{ z \}$ と $\{ x \}$ です。翻訳は$\lambda.\lambda.1\,0\,z$および$\lambda.\lambda.1\,0\,x$です。
3. いいえ。外部変数の名前を $u$ に変更すると、本体は $u(\lambda x.x)$、$u(\lambda x.u)$、および $\lambda x.x \neq_\alpha \lambda x.u$ になります。翻訳は$\lambda.0\,(\lambda.0)$および$\lambda.0\,(\lambda.1)$です。
4. はい。どちらの用語でも、内側の $\lambda x$ は $x$ をバインドし、外側の $\lambda$ は何もバインドしません。どちらも $\lambda.\lambda.0$ に変換されます。
:::

::: solution exr:ulc-rename
1. $\lambda y$: $y \neq x$、$x$ は $x y$ で無料、$y$ は $y z$ で無料であるため、第 5 条が適用されます。最初の候補 $y'$ は $x$ ではなく、$\{ x, y \} \cup \{ y, z \}$ にもありません。結果は$\lambda y'.(x y')[x := y z] = \lambda y'.y z y'$です。
2. $\lambda x$: $x \neq z$、$z$ は本体で空き、$x$ は $x y$ で空きであるため、第 5 項により、$x$ の名前が $\{ x, z \} \cup \{ x, y \}$ にない最初の候補である $x'$ に変更されます。 $(\lambda y.x y z)[x := x']$ の名前変更では、$\lambda y$ で句 4 を使用します。$y \neq x$、$x$ は $x y z$ では空き、$y$ は $x'$ では空きではないため、本体は $\lambda y.x' y z$ になります。次に、$[z := x y]$ の場合、$y$ は $x y$ で空いているため、条項 5 が $\lambda y$ に適用され、$y$ の名前が $y'$ に変更されます。結果は$\lambda x'.\lambda y'.x' y'(x y)$です。
3. 変数 $x$ は $y(\lambda x.x y)$ では自由ではないため、条項 3 が外側の $\lambda y$ に適用され、用語は変更されません: $\lambda y.y(\lambda x.x y)$。

関数 `SubstNamed` は同じ 3 つの結果を返します。パート 1 では $\lambda y$ から $\lambda y'$ に、パート 2 では $\lambda x$ から $\lambda x'$ および $\lambda y$ から $\lambda y'$ に名前が変更されます。
:::

::: solution exr:ulc-develop
1. @def:ulc-development に続き、$M$ の誘導により。変数はルール 1 により $x \Rightarrow x$ を与えます。$M = \lambda x.P$ の場合、帰納仮説 $P \Rightarrow P^*$ とルール 2 により $M \Rightarrow \lambda x.P^*$ が与えられます。 $M = (\lambda x.P) Q$ の場合、仮説 $P \Rightarrow P^*$ および $Q \Rightarrow Q^*$ とルール 4 により、$M \Rightarrow P^*[x := Q^*]$ が得られます。それ以外の場合は $M = P Q$、ルール 3 は $M \Rightarrow P^* Q^*$ を与えます。
2. $\omega$ は通常の形式なので、$\Omega^* = (x x)[x := \omega] = \Omega$。 2期は$((\lambda y.y x)z)^* = z x$なので$M^* = (z x)[x := w] = z w$。 3 つ目は、$D = \lambda x.x x x$、$M^* = (x x x)[x := D] = D D D$、@prop:ulc-omega の $T_1$ という用語です。
3. $(\lambda y.(\lambda z.z)y)^* = \lambda y.y$、したがって $M^* = (x x)[x := \lambda y.y] = (\lambda y.y)(\lambda y.y)$、これは redex です。次に、$M^{**} = y[y := \lambda y.y] = \lambda y.y$、@sec:ulc-strategies のテーブルの行 13 の標準形式です。 $M^*$ の redex は代替によって作成されたため、$M$ の開発はそれを契約できませんでした。
:::

::: solution exr:ulc-weak-not-strong
1. $K I \Omega$、閉まっています。 $\lambda x.x$ には 2 つのステップ (表の行 6) で到達し、$K I \Omega \to_\beta K I \Omega$ には $\Omega$ 内のステップで到達します。
2. $P$ を $M$ の部分項とし、$P = P_0 \to_\beta P_1 \to_\beta \cdots$ を無限大とします。 @def:ulc-beta-eta の 3 つのクロージャ ルールにより、$P$ の代わりに $M$ 内でこれらの各ステップが許可されるため、$M$ も無限リダクションになります。逆に、$M$ が強く正規化している場合、$P$ も強く正規化しています。
3. $(\lambda x.y)\,\Omega$ は弱く正規化されており、その部分項 $\Omega$ には正規形がありません。
4. $M = N = \omega = \lambda x.x x$。これは正規形であるため、強く正規化されており、$\omega\,\omega = \Omega$ には正規形がありません。
:::

::: solution exr:ulc-eta
η ステップは、自由変数 $\operatorname{FV}(\lambda x.P x) = \operatorname{FV}(P)$ ($x \notin \operatorname{FV}(P)$ 以降) を変更せず、クロージャ ルールによって項の残りの部分が保持されます。次に、$M$ のサイズを推定し、2 つのステップの場所を見てください。

両方のステップが同じ場所にある場合は、$N_1 = N_2$。 $M = P Q$ とステップが異なる部分にある場合 (たとえば、$P \to_\eta P'$ と $Q \to_\eta Q'$)、$P' Q$ と $P Q'$ は両方とも $P' Q'$ にステップします。両方のステップがアプリケーションの同じ部分にある場合、または両方が $\lambda$ の本体にある場合、帰納仮説により $N_1 = N_2$ または 1 つのステップで共通のリダクションが得られます。閉鎖ルールにより、それが $M$ に引き継がれます。

残りの 1 つのケースには、ルートに 1 つのステップ $M = \lambda x.P x \to_\eta P = N_1$ があり、$x \notin \operatorname{FV}(P)$ があり、もう 1 つのステップが本体内に $P x$ あります。変数にはステップがなく、$P x$ は λ 抽象化ではないため、ステップは $P$ 内にあります: $P \to_\eta P'$ および $N_2 = \lambda x.P' x$。 $\operatorname{FV}(P') = \operatorname{FV}(P)$ 以降、変数 $x$ は $P'$ では空いていないため、$N_2 \to_\eta P'$ になります。そして$N_1 = P \to_\eta P'$。したがって、$P'$ が一般的なリダクトです。
:::

::: solution exr:ulc-substitution-lemma-fails
$M = y$、$N = z$、$L = x$ を計算すると、$x \in \operatorname{FV}(L)$ になります。左側が$y[x := z][y := x] = y[y := x] = x$です。右側が$y[y := x][x := z[y := x]] = x[x := z] = z$です。これらは異なります。証明では、$L[x := N[y := L]] = L$ が必要な $M = y$ の場合の条件を使用します。
:::

::: solution exr:ulc-twenty
$\lambda x.\lambda y.x$の場合は$K$と書きます。行 5、通常の順序:
$$ S K K \to_\beta (\lambda y.\lambda z.K z(y z))K \to_\beta \lambda z.K z(K z) \to_\beta \lambda z.(\lambda y.z)(K z) \to_\beta \lambda z.z. $$
適用順序も同じ最初のステップを踏みます。次に、左端の最も内側の Redex は、ルートではなく、関数内の $K z$ になります。
$$ (\lambda y.\lambda z.K z(y z))K \to_\beta (\lambda y.\lambda z.(\lambda y.z)(y z))K \to_\beta (\lambda y.\lambda z.z)K \to_\beta \lambda z.z. $$
どちらも $4$ ステップを実行します。行 13、通常の順序:
$$ (\lambda x.x x)(\lambda y.(\lambda z.z)y) \to_\beta (\lambda y.(\lambda z.z)y)(\lambda y.(\lambda z.z)y) \to_\beta (\lambda z.z)(\lambda y.(\lambda z.z)y) \to_\beta \lambda y.(\lambda z.z)y \to_\beta \lambda y.y, $$
$4$ステップで。適用順序により、最初に引数が減ります: $(\lambda x.x x)(\lambda y.y) \to_\beta (\lambda y.y)(\lambda y.y) \to_\beta \lambda y.y$、$3$ ステップ。行 19 には各ステップに 1 つの redex があるため、2 つの戦略は一致します。
$$ \begin{aligned} (\lambda n.\lambda f.\lambda x.f(n f x))(\lambda f.\lambda x.f x) &\to_\beta \lambda f.\lambda x.f((\lambda f.\lambda x.f x)f x) \\ &\to_\beta \lambda f.\lambda x.f((\lambda x.f x)x) \to_\beta \lambda f.\lambda x.f(f x), \end{aligned} $$
$3$ステップで。 `examples` で実行されるコマンド `go run ./F7/ulc/cmd/ulc 'S K K'` および `go run ./F7/ulc/cmd/ulc -a 'S K K'` はこれらのトレースを出力し、他の 2 行のコマンドも同様に出力します。
:::

::: solution exr:ulc-lean-shift
以下のファイルは Lean 4 でチェックされました。 `Tm.size_shift` の証明は、@prop:ulc-shift の証明と同様に、一度にすべてのカットオフについて項の帰納法によって行われます。インデックスの場合、`if` の両方のブランチは、サイズ $1$ の項を与えます。

```lean
inductive Tm where
  | var : Nat → Tm
  | lam : Tm → Tm
  | app : Tm → Tm → Tm
  deriving Repr, DecidableEq

def Tm.shift (c : Nat) : Tm → Tm
  | .var i => if i < c then .var i else .var (i + 1)
  | .lam m => .lam (m.shift (c + 1))
  | .app m n => .app (m.shift c) (n.shift c)

def Tm.size : Tm → Nat
  | .var _ => 1
  | .lam m => m.size + 1
  | .app m n => m.size + n.size + 1

example : Tm.shift 0 (.var 3) = .var 4 := rfl
example : Tm.shift 1 (.var 0) = .var 0 := rfl
example : Tm.shift 0 (.app (.var 0) (.lam (.app (.var 0) (.var 1)))) =
    .app (.var 1) (.lam (.app (.var 0) (.var 2))) := rfl

theorem Tm.size_shift (m : Tm) (c : Nat) : (m.shift c).size = m.size := by
  induction m generalizing c with
  | var i =>
    simp only [Tm.shift]
    split <;> rfl
  | lam m ih => simp [Tm.shift, Tm.size, ih]
  | app m n ihm ihn => simp [Tm.shift, Tm.size, ihm, ihn]
```
:::

::: solution exr:ulc-substitution-alpha
1. $M$ のサイズの帰納法により。 $M$ が変数の場合、それは $x$ ではなく、節 1 は $M$ を与えます。 $M = P Q$ の場合、$x$ はどちらの部分でも自由ではなく、帰納仮説を含む節 2 により $P Q$ が与えられます。 $M = \lambda y.P$ の場合、$y = x$ または $x \notin \operatorname{FV}(P)$、および条項 3 により $\lambda y.P$ が与えられます。

自由変数の場合、$M$ のサイズを $x \in \operatorname{FV}(M)$ で帰納します。 $M = x$の場合、両側は$\operatorname{FV}(N)$になります。 $M = P Q$ の場合、$x$ が空いている部分は帰納法仮説に従い、$x$ が空いていない部分はパート 1 によって変更されません。 $M = \lambda y.P$ と $y \neq x$ および $x \in \operatorname{FV}(P)$ の場合、4 項により $\operatorname{FV}(P[x := N]) \setminus \{ y \} = ((\operatorname{FV}(P) \setminus \{ x \}) \cup \operatorname{FV}(N)) \setminus \{ y \}$ が得られます。これは、$y \notin \operatorname{FV}(N)$ 以降の $(\operatorname{FV}(M) \setminus \{ x \}) \cup \operatorname{FV}(N)$ です。項 5 は、$P$ の代わりに $P[y := z]$、$y$ の代わりに $z$ を使用した同じ計算です。帰納法仮説は、$P$ のサイズを持つ $P[y := z]$ に適用され、$z$ は $P$ と $N$ のどちらにも空きません。

2. まず名前変更に関する補題: $w$ が $P$、$N$、$P[x := N]$、$x$、$y \neq x$、$y \notin \operatorname{FV}(N)$ のいずれにも存在しない場合は、$(P[x := N])\{w/y\} =_\alpha P\{w/y\}[x := N]$ になります。 $P$ のサイズで帰納法により成り立ちます。ここで、$N$ には空き $y$ も $w$ も含まれておらず、$P[x := N]$ のどこにも $w$ が発生しないため、左側の $y$ の $w$ による置換はキャプチャできません。両者は第 5 条で選択する名前が異なる可能性があるため、α までしか合意しません。 $P[x := N]$ の条件が必要です。$P = \lambda u.x y$、$N = u$、および $w = u'$ の場合、5 節で $\lambda u$ の名前が $\lambda u'$ に変更され、左側は $\lambda u'.u u'$、右側は $\lambda u''.u u'$ になります。補題から、$y \neq x$ と $x \in \operatorname{FV}(P)$ の場合、そのようなすべての $w$ について、
$$ (\lambda y.P)[x := N] =_\alpha \lambda w.(P\{w/y\}[x := N]), $$
4 項で右側が $\lambda y.P[x := N]$ の $y$ から $w$ に名前を変更し、5 項で $z$ から $w$ に名前を変更しているためです。

次に、$M$ のサイズを $M =_\alpha M'$ に誘導します。変数と応用は、@def:ulc-alpha の節と帰納仮説から続きます。 $M = \lambda y.P$ と $M' = \lambda y'.P'$ にしましょう。 $x$ が $M$ で空いていない場合、$M'$ でも空いておらず (@prop:ulc-alpha)、パート 1 では $M[x := N] = M =_\alpha M' = M'[x := N]$ が与えられます。それ以外の場合は、$M$、$M'$、$N$、$M[x := N]$、$M'[x := N]$、$x$ のいずれにも含まれない $w$ を選択します。次に、$P\{w/y\} =_\alpha P'\{w/y'\}$ です。節 3 の新しい変数の選択は重要ではないためです。これらの項は $M$ より小さいため、帰納法仮説では $P\{w/y\}[x := N] =_\alpha P'\{w/y'\}[x := N]$ が得られ、上の表示では $M[x := N] =_\alpha M'[x := N]$ が得られます。
:::

::: solution exr:ulc-de-bruijn-proof
まず 2 つの事実が挙げられます。 $N$ で $\Gamma$ の名前が空いていない場合は、$N$ の帰納法により、$\ulcorner N \urcorner_\Gamma = \ulcorner N \urcorner$ になります。また、$\ulcorner N \urcorner$ にはそれを示すインデックスがないため、シフトごとに固定されたままになります。実際、ルートの下の深さ $e$ では、インデックスは $e$ より小さく、シフト変更は少なくとも $c + e$ のインデックスのみです。

ここで、$M$ のバインド変数が $x$ および $N$ の自由変数とは異なるものとします。長さ $k$ の $M$ の束縛変数名のリスト $\Gamma$ ごとに、$M$ に対する帰納法によって、$\ulcorner M[x := N] \urcorner_\Gamma = \ulcorner M \urcorner_{x, \Gamma}[k := \ulcorner N \urcorner]$ を証明します。リスト $x, \Gamma$ では、名前 $x$ にはインデックス $k$ があり、$\Gamma$ にはありません。

$M = x$の場合、左側が$\ulcorner N \urcorner_\Gamma = \ulcorner N \urcorner$、右側が$k[k := \ulcorner N \urcorner] = \ulcorner N \urcorner$となります。 $M$ が $\Gamma$ 内の変数 $y \neq x$ である場合、両側は同じインデックス $i < k$ になります。 $y$ が $\Gamma$ にない場合、両側は $y$ になります。応用は帰納仮説から導き出されます。 $M = \lambda y.P$ の場合は、$y \neq x$ および $y \notin \operatorname{FV}(N)$、つまり、条項 4 による $M[x := N] = \lambda y.P[x := N]$、または @exr:ulc-substitution-alpha の条項 3 とパート 1 による。左側は $\lambda.\ulcorner P[x := N] \urcorner_{\Gamma, y}$ で、帰納法仮説によれば、長さ $k + 1$ のリスト $\Gamma, y$ に対して、$\lambda.(\ulcorner P \urcorner_{x, \Gamma, y}[k + 1 := \ulcorner N \urcorner])$ になります。右側は$(\lambda.\ulcorner P \urcorner_{x, \Gamma, y})[k := \ulcorner N \urcorner] = \lambda.(\ulcorner P \urcorner_{x, \Gamma, y}[k + 1 := \mathrm{shift}^1_0(\ulcorner N \urcorner)])$、シフトは$\ulcorner N \urcorner$固定のままです。

$k = 0$ を使用すると、$\ulcorner M[x := N] \urcorner = \ulcorner M \urcorner_x[0 := \ulcorner N \urcorner]$ になります。定理では、$\mathrm{shift}^1_0(\ulcorner N \urcorner) = \ulcorner N \urcorner$、およびそれを指す $\ulcorner M \urcorner_x$ の唯一のインデックスは、代入によって置き換えられる $x$ のインデックスであるため、$\mathrm{shift}^{-1}_0$ は結果を固定したままにします。定理のパート 1 により、バインドされた名前の選択はどちらの側でも変わりません。
:::

::: solution exr:ulc-triangle-proof
まず、$M \Rightarrow M'$ は、ルールの帰納法により、$\operatorname{FV}(M') \subseteq \operatorname{FV}(M)$ を暗示します。ルール 1 ～ 3 は直接的なものです。ルール 4 では、@exr:ulc-substitution-alpha による $\operatorname{FV}(M'[x := N']) \subseteq (\operatorname{FV}(M') \setminus \{ x \}) \cup \operatorname{FV}(N')$ とその 1 があり、これは帰納仮説によって $\operatorname{FV}((\lambda x.M) N)$ に含まれます。

$N \Rightarrow N'$ を修正し、$M \Rightarrow M'$ のルールに準拠します。 @sec:ulc-terms の規則により、$M$ のバインド変数は $x$ ではなく、$N$ で自由ではないため、$N'$ でも自由ではありません。

1. $M = M'$ は変数です。 $x$の場合は$M[x := N] = N \Rightarrow N' = M'[x := N']$。それ以外の場合は、両側が変数となり、ルール 1 が適用されます。
2. $M = \lambda y.P \Rightarrow \lambda y.P'$。次に、$M[x := N] = \lambda y.P[x := N]$、帰納仮説とルール 2 により $\lambda y.P[x := N] \Rightarrow \lambda y.P'[x := N'] = M'[x := N']$ が得られます。
3. $M = P Q \Rightarrow P' Q'$。両方の部分とルール 3 の帰納仮説。
4. $M = (\lambda y.P) Q \Rightarrow P'[y := Q']$、$P \Rightarrow P'$ および $Q \Rightarrow Q'$。次に、$M[x := N] = (\lambda y.P[x := N])\, Q[x := N]$、帰納仮説を使用したルール 4 により、$M[x := N] \Rightarrow P'[x := N'][y := Q'[x := N']]$ が得られます。変数 $y \neq x$ と条件 $y \notin \operatorname{FV}(N')$ を含む置換補題 (@thm:ulc-substitution-lemma) は、この項が $P'[y := Q'][x := N'] = M'[x := N']$ であることを示します。
:::

::: solution exr:ulc-church-rosser-proof
関係 $\downarrow$ は帰納的 ($P = M$ を取る) であり、対称的です。推移性については、$M \twoheadrightarrow_\beta P_1$、$N \twoheadrightarrow_\beta P_1$、$N \twoheadrightarrow_\beta P_2$、$L \twoheadrightarrow_\beta P_2$ とします。 $N$ に @thm:ulc-church-rosser を適用すると、$P_1 \twoheadrightarrow_\beta Q$ と $P_2 \twoheadrightarrow_\beta Q$ を備えた $Q$、さらに $M \twoheadrightarrow_\beta Q$ と $L \twoheadrightarrow_\beta Q$ が存在します。 $M \to_\beta N$ の場合、$N$ は一般的なリダクトであるため、$\downarrow$ には $\to_\beta$ が含まれます。 $=_\beta$は$\to_\beta$を含む最小同値関係であるため、$\downarrow$に含まれます。逆に、$M \twoheadrightarrow_\beta P$ と $N \twoheadrightarrow_\beta P$ は $M =_\beta P =_\beta N$ になります。 @prop:ulc-unique-normal-formのパート1です。

通常形式の $N$ を含む $M =_\beta N$ の場合、パート 1 では、$M \twoheadrightarrow_\beta P$ および $N \twoheadrightarrow_\beta P$ を含む $P$ が与えられます。標準形式の項にはステップがないため、$P = N$、$M \twoheadrightarrow_\beta N$ となります。
:::

::: solution exr:ulc-nu
1. 木を無限にしましょう。ルートには有限の多くの子があり、ルート以外のすべてのノードはそのうちの 1 つの下にあるため、ある子のサブツリーは無限になります。そのような子供を選択し、それを繰り返します。これにより、ツリーには存在しないルートからの無限パスが得られます。
2. ツリーのノードを有限縮小 $M = M_0 \to_\beta \cdots \to_\beta M_n$ とし、そのような縮小の子を 1 ステップによる拡張とします。用語には有限の数のリデックスがあるため、各ノードには有限の数の子があり、無限のパスは $M$ の無限の縮小になります。パート 1 までにツリーは有限であるため、そのリダクションの長さは最大 $\nu(M)$ になります。 $M \to_\beta N$ の場合、$N \in \mathrm{SN}$、および前にステップ $M \to_\beta N$ を付けた $N$ の最長の短縮は、$\nu(M) \ge \nu(N) + 1$ を示します。
3. 最上位項から $z z$ までの @fig:ulc-opening のすべてのパスには $2$ または $3$ ステップがかかり、$z z$ にはステップがないため、最長のリダクションには $3$ ステップがあります。
:::

::: solution exr:ulc-church1941
1. $K = \lambda x.\lambda y.x$ では、変数 $y$ が本体 $x$ 内で空きません。 $I = \lambda x.x$ および $\omega = \lambda x.x x$ では、変数は本体内で自由であり、$\Omega$ は λI 項の適用です。 $\lambda x.y$ では、変数 $x$ は $y$ では空きません。
2. ステップ上の誘導により。ルートのステップの場合、$(\lambda x.M) N \to_\beta M[x := N]$ と $x \in \operatorname{FV}(M)$、@exr:ulc-substitution-alpha は $\operatorname{FV}(M[x := N]) = (\operatorname{FV}(M) \setminus \{ x \}) \cup \operatorname{FV}(N) = \operatorname{FV}((\lambda x.M) N)$ になります。 $M[x := N]$ 内の各 $\lambda z.P$ は、$M$ または $N$ 内の 1 つから、または第 5 項の名前変更から取得され、その本体は同じ式によって自由変数 $z$ を保持します。 $\lambda z.P$ 内のステップは $P$ の自由変数を保持するため、本体内で $z$ を自由に保ちます。
3. $x \in \operatorname{FV}(M)$ 以降、@def:ulc-substitution の句 1 により、$N$ のコピーが $M[x := N]$ に配置されます。条項 5 の名前変更は、$M$ のバインドされた変数のみを変更し、$N$ の自由変数はキャプチャされません。 $N$ の無限縮小は、クロージャー ルールに従って、このコピー内で実行されます。
4. $(\lambda x.y)\,\Omega$ では、ルートのステップで $\Omega$ が削除され、無限の縮小が行われます。これには $\lambda x$ が必要ですが、本体には $x$ がありません。 $K I \Omega$ では、2 番目のステップ $(\lambda y.I)\,\Omega \to_\beta I$ が $\Omega$ を削除し、$\lambda y$ は $K$ から来ています。パート 3 では、λI 項のどのステップもそのような部分項を削除しません。 Church と Rosser はさらに証明しました。λI 計算では、正規形の項が [@churchrosser1936] を強く正規化しています。 Barendregt はこれを λI [@barendregt1984, Section 11.3] の保存定理として与えています。
:::

::: solution exr:ulc-takahashi
並列リダクション $\Rightarrow$ は、これら 4 つのルールとの関係が最も小さいです。まず、各変数の $a \Rightarrow a$ と、$\mathsf{K}$ および $\mathsf{S}$ です。次に、$P \Rightarrow P'$ と $Q \Rightarrow Q'$ の場合は、$P Q \Rightarrow P' Q'$ になります。 3 番目に、$P \Rightarrow P'$ の場合は、$Q$ ごとに $\mathsf{K} P Q \Rightarrow P'$ になります。 4 番目、$P \Rightarrow P'$、$Q \Rightarrow Q'$、$R \Rightarrow R'$ の場合は、$\mathsf{S} P Q R \Rightarrow P' R'(Q' R')$。各項の @lem:ulc-parallel、$P \Rightarrow P$ と同様に、ステップは並列ステップであり、並列ステップは一連のステップです。完全な開発は、各原子の $a^* = a$、その他すべてのアプリケーションの $(\mathsf{K} P Q)^* = P^*$、$(\mathsf{S} P Q R)^* = P^* R^*(Q^* R^*)$、および $(P Q)^* = P^* Q^*$ です。

三角形プロパティ: $M \Rightarrow N$ の場合は $N \Rightarrow M^*$。 $M$ のサイズの帰納法により。原子には $N = M = M^*$ があります。 $M = \mathsf{K} P Q$ の場合、2 つのケースがあります。 $N = P'$ と $P \Rightarrow P'$、および帰納仮説により $P' \Rightarrow P^* = M^*$ が得られます。あるいは最後のルールが適用ルールです。すると、$\mathsf{K} P$ はステップの形ではないので、$N = \mathsf{K} P' Q'$ となり、$\mathsf{K}$ と $P' \Rightarrow P^*$ のルールにより、$N \Rightarrow P^*$ が得られます。 $M = \mathsf{S} P Q R$ の場合、$N = P' R'(Q' R')$ のいずれか、および帰納仮説を 3 回適用するためのルールは $N \Rightarrow P^* R^*(Q^* R^*)$ になります。または $N = \mathsf{S} P' Q' R'$、$\mathsf{S}$ のルールでも同じになります。他のすべてのアプリケーション $M = P Q$ には、アプリケーションのルールのみが適用されるため、$N = P' Q'$、および $N \Rightarrow P^* Q^* = M^*$ になります。 λ 計算とは異なり、ステップは部分項を移動するだけであるため、置換補題は必要ありません。

したがって、$\Rightarrow$ はダイヤモンドのプロパティを持ち、その後のコメント付きの @lem:ulc-tiling はステップが合流していることを示しています。
:::
