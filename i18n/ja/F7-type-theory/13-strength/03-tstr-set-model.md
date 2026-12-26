---
title: 「セットモデル」
---

@sec:tstr-ways の 2 番目のメソッドは、型をセットとして解釈します。このセクションでは、そのようなモデルサウンドを証明し、その中のLeanの公理をチェックし、有限集合上で計算します。

## セットとしてのタイプ

::: definition def:tstr-set-model (セットモデル)
型理論の **集合モデル** は、各コンテキスト $\Gamma$ に環境の集合 $[\![\Gamma]\!]$ を与え、$\Gamma$ の各型 $A$ に各 $\gamma \in [\![\Gamma]\!]$ の集合 $[\![A]\!]\gamma$ を与え、各項 $\Gamma \vdash t : A$ にメンバー $[\![t]\!]\gamma \in [\![A]\!]\gamma$ を与えます。定義上、等しい用語は等しい値を持たなければなりません。 Π タイプ、λ、およびアプリケーションは次のように読み取られます。
$$ [\![\Pi x{:}A.B]\!]\gamma = \prod_{a \in [\![A]\!]\gamma} [\![B]\!](\gamma, a) , \qquad [\![\lambda x{:}A.\,t]\!]\gamma = \bigl( a \mapsto [\![t]\!](\gamma, a) \bigr) , \qquad [\![f\,u]\!]\gamma = [\![f]\!]\gamma\,\bigl([\![u]\!]\gamma\bigr) , $$ {#eq:tstr-pi}
ここで、積は、$[\![A]\!]\gamma$ 上のすべての関数 $g$ と、各 $a$ の $g(a) \in [\![B]\!](\gamma, a)$ のセットです。
:::

::: lean def:tstr-set-model
:::

Leanのセットモデルでは、`Nat`はセットの$\mathbb{N}$、$\bot$は$\emptyset$となります。命題は最大 1 つのメンバーを含むセットであるため、`Prop` は 2 つの真理値のセット $\{\emptyset, \{\emptyset\}\}$ であり、各証明の値は $\emptyset$ になります。 1 つの命題のすべての証明は同じ値を持ち、証明の無関係性が検証されます (@prop:univ-irrelevance)。コドメインが命題であるΠ型も命題ですが、@eq:tstr-piの積は関数の集合であり真理値ではありません。したがって、Carneiro は、各 $[\![B]\!](\gamma, a)$ が空でない場合は $\{\emptyset\}$ として読み取り、それ以外の場合は $\emptyset$ として読み取り、各 λ を命題と証明の各適用に値 $\emptyset$ [@carneiro2019] として与えます。 `Type u` は、@sec:univ-sizes と同様、アクセスできない基数にある累積階層のステージ $V_{\kappa_u}$ です。 @fig:tstr-set-modelはΠ型の読みを示します。

::: figure fig:tstr-set-model {fig=f7-tstr-set-model width=1.0}
セットモデル内の依存型。タイプ $A$ は 3 つのメンバーのセットであり、各メンバーの上に $a$ セット $B(a)$ が立っています。 $\Pi x{:}A.B$ のメンバーは、列を通るパスとして描画された各セット $B(a)$ 内の 1 つの点 $g(a)$ を選択する関数です。こちらは$|\Pi x{:}A.B| = 2 \cdot 3 \cdot 2 = 12$。
:::

## 単純型の健全性

単純型計算の場合、モデルには基本型 $o$ に対して 1 つのセット $X$ が必要です。次に、$[\![o]\!] = X$、$[\![A \to B]\!]$ は、$[\![A]\!]$ から $[\![B]\!]$ までのすべての関数のセットです。 $\Gamma$ の環境 $\rho$ は、$\Gamma$ の各変数 $x : A$ にメンバー $\rho(x) \in [\![A]\!]$ を与えます。用語の値は、
$$ [\![x]\!]\rho = \rho(x) , \qquad [\![\lambda x{:}A.\,M]\!]\rho = \bigl( a \mapsto [\![M]\!]\rho[x \mapsto a] \bigr) , \qquad [\![M\,N]\!]\rho = [\![M]\!]\rho\,\bigl([\![N]\!]\rho\bigr) . $$ {#eq:tstr-stlc-value}

::: theorem thm:tstr-set-model (セットモデルの健全性)
$X$ をセットとし、$\rho$ を $\Gamma$ の環境とします。単純に入力された微積分の → フラグメント:

1. $\Gamma \vdash M : A$の場合は$[\![M]\!]\rho \in [\![A]\!]$。
2. $\Gamma \vdash M : A$ と $M =_{\beta\eta} N$ の場合は、$[\![M]\!]\rho = [\![N]\!]\rho$。
:::

::: proof
パート 1 は帰納法による導出です。変数の値は $\rho(x) \in [\![A]\!]$ です。タイプ $A \to B$ の $\lambda x{:}A.M$ の場合、帰納法仮説により $a \in [\![A]\!]$ ごとに $[\![M]\!]\rho[x \mapsto a] \in [\![B]\!]$ が与えられるため、値は $[\![A]\!]$ から $[\![B]\!]$ までの関数になります。 $M\,N$ の場合、$[\![A]\!]$ のメンバーに適用される $[\![A \to B]\!]$ の関数は、$[\![B]\!]$ のメンバーになります。

パート 2 では、最初に、$M$ の帰納法によって置換補題 $[\![M[x := N]]\!]\rho = [\![M]\!]\rho[x \mapsto [\![N]\!]\rho]$ を証明します。変数 $x$ の場合、両側は $[\![N]\!]\rho$ であり、別の変数の場合、両側は $\rho(y)$ です。アプリケーションの場合、帰納仮説による両側は部分の値の適用です。 $y$フレッシュの$\lambda y{:}B.M_1$の場合、両側とも$b$を$[\![M_1]\!]\rho[x \mapsto [\![N]\!]\rho][y \mapsto b]$に送信する関数です。 2 つの関数はそれぞれの $b$ で一致するため、等しいセットになります。

ルートの β ステップは $[\![(\lambda x{:}A.M)\,N]\!]\rho = [\![M]\!]\rho[x \mapsto [\![N]\!]\rho] = [\![M[x := N]]\!]\rho$ になります。 $M$ では $x$ が空いていないため、ルートの η ステップは $[\![\lambda x{:}A.\,M\,x]\!]\rho = (a \mapsto [\![M]\!]\rho\,(a)) = [\![M]\!]\rho$ になります。項内のステップによって 1 つの部分が変更され、その部分は、根格をベースとして、ステップの位置に対する帰納法によってその値が維持されます。項全体の値はその部分の値から計算され、λ の下のステップでは同じ方程式によって各引数の関数が変更されます。したがって、各ステップは値を保持し、両方向のステップのチェーンである $=_{\beta\eta}$ も保持します。
:::

::: lean thm:tstr-set-model
:::

したがって、$X = \emptyset$ の場合、基本型 $o$ の → フラグメントには、その値が $\emptyset$ のメンバーになるため、型 $o$ の終了項がありません。空ではない $X$ では、異なる値を持つ項は βη に等しくありません。 @exr:tstr-set-model-sums は積と和を加算します。

## 集合モデルの公理

::: proposition prop:tstr-axioms-sound (The axioms of Lean hold in the set model) {lean="none: the set model of Lean is not defined in Lean"}
Leanのセットモデルでは、`propext`、`Classical.choice`、`Quot.sound`のタイプにメンバーが存在します。したがって、設定モデルが存在する場合、3 つの公理を使用したLeanは一貫しています。
:::

::: proof
タイプ `a = b` には、まさに $[\![a]\!] = [\![b]\!]$ のメンバーがあります。 `propext : (a ↔ b) → a = b` の型は命題に対する Π 型です。上記の解釈によると、$[\![a]\!]$ と $[\![b]\!]$ が両方とも空であるか、両方とも空ではない場合、$[\![a \leftrightarrow b]\!]$ は正確には空ではありません。それぞれは $\emptyset$ または $\{\emptyset\}$ なので、それらは等しく、$[\![a = b]\!] = \{\emptyset\}$ になります。したがって、`propext` の型は値 $\{\emptyset\}$ を持ち、メンバーは $\emptyset$ です。

`Classical.choice : Nonempty α → α` の場合、$[\![\alpha]\!]$ が空でない場合、セット $[\![\mathrm{Nonempty}\,\alpha]\!]$ は正確に $\{\emptyset\}$ になります。ユニバース $V_{\kappa_u}$ はセットであるため、ZFC の選択公理により、空ではない各 $A \in V_{\kappa_u}$ のメンバー $F(A) \in A$ を選択する関数 $F$ があります。 `Classical.choice` を $A$ と証明 $\emptyset$ を $F(A)$ に送信する関数として読み取ってください。 `Quot.sound` の場合、`Quot r` を @thm:lkern-quot-sound と同様に、$r$ を含む最小同値関係のクラスの集合として読み替えます。 $r\,a\,b$ が成立する場合、$a$ と $b$ には 1 つのクラスがあり、これが `Quot.sound` の言うことです。

3 つの公理を使用する $\bot$ の閉じた項は、$[\![\bot]\!] = \emptyset$ の値を持ちます。
:::

## 有限モデル

有限集合 $X$ では、単純型微積分のモデルは有限であり、プログラムはそれを計算できます。 $|X| = k$ の場合は、$|[\![o]\!]| = k$ と $|[\![A \to B]\!]| = |[\![B]\!]|^{|[\![A]\!]|}$。 2 つの要素にわたって、$o \to o$ には $2^2 = 4$ メンバーがあり、$(o \to o) \to o \to o$ には $4^4 = 256$ があります。 @fig:tstr-finite は 4 つの機能を示します。

::: figure fig:tstr-finite {fig=f7-tstr-finite width=1.0}
$X = \{0, 1\}$以上のモデル。左側は、$o \to o$ の 4 つのメンバーです。2 つの定数、アイデンティティとスワップ、それぞれが $X$ から $X$ への矢印として描かれています。右側は、4 つの機能のそれぞれにおける数字 $0$ から $5$ の値です。 $1$、$3$、$5$ の行は等しく、1 つの色合いを持ち、$2$ と $4$ の行は等しく、別の色合いを持ちます。
:::

::: algorithm alg:tstr-finite-model (The finite set model) {lean="none: the algorithm needs a normalizer for the terms of the arrow fragment and a test of equal values, which are not yet in Lean"}
入力: 数値 $k \ge 1$、コンテキスト $\Gamma$、および → フラグメントの用語 $\Gamma \vdash M : A$。出力: $M$ の正規形、および $M$ とその正規形が同じ値を持つことのチェック。

1. 各タイプのメンバーをリストします。$o$ の場合は $X = \{0, \ldots, k - 1\}$、$A \to B$ の場合は、$A$ のリストから $B$ のリストまでのすべての値のテーブルです。
2. 各 λ に対して Go 関数を使用して、@eq:tstr-stlc-value によって $M$ の値を計算します。
3. $M$を2章(@thm:stlc-weak-normalization)の手順で正規化します。
4. $\rho$ または $\Gamma$ の各環境について、$M$ の値とその正規形式の値を比較します。 2 つの関数は、ドメインのリストの各メンバーで一致する場合、等しいと見なされます。
:::

```go file=examples/F7/tstr/model.go region=tstr-eval
// Eval gives the value of a term of the → fragment. The list env holds the
// values of the bound variables, the innermost last, and rho holds the
// values of the free variables.
func (s Model) Eval(m *stlc.Tm, env []Value, rho map[string]Value) Value {
    switch m.Kind {
    case ulc.Var:
        return env[len(env)-1-m.Index]
    case ulc.Free:
        return rho[m.Name]
    case ulc.Lam:
        return Fun(func(x Value) Value {
            return s.Eval(m.Body, append(env[:len(env):len(env)], x), rho)
        })
    }
    return s.Eval(m.Fun, env, rho).(Fun)(s.Eval(m.Arg, env, rho))
}
```

第 2 章の用語では、`tstr -k 2 -sound` は正規化のタイプ、ステップ数、正規形式を出力します。各用語はステップ 4 のチェックに合格しました。

```text
I         o → o               0 steps  λx.x
K         o → o → o           0 steps  λx.λy.x
S K I     o → o               5 steps  λz.z
twice f   o → o               1 step   λx.f(fx)
2         (o → o) → o → o     0 steps  λf.λx.f(fx)
add 2 1   (o → o) → o → o     6 steps  λf.λx.f(f(fx))
mult 2 2  (o → o) → o → o     6 steps  λf.λx.f(f(f(fx)))
2 2       (o → o) → o → o     5 steps  λx.λx'.x(x(x(xx')))
2 2 2     (o → o) → o → o    24 steps  λx.λx'.x(x(x(x(x(x(x(x(x(x(x(x(x(x(x(xx')))))))))))))))
```

モデルは健全ですが、有限モデルはすべての正規形を分離するわけではありません。第 2 章の数字 $\overline{n}$ の値は $f \mapsto f^n$ です。コマンド `tstr -k 2 -table 5` は、$o \to o$ の $f$ ごとに $f^n$ を出力し、リスト $f(0)\,f(1)$ として記述します。

```text
     00 10 01 11
  0  01 01 01 01
  1  00 10 01 11
  2  00 01 01 11
  3  00 10 01 11
  4  00 01 01 11
  5  00 10 01 11
```

$1$、$3$、および $5$ の行は等しく、$2$ と $4$ の行も同様です。したがって、$\overline{2}$ と $2\,2\,2$ は同じ値になりますが、通常の形式 $\overline{2}$ と $\overline{16}$ は異なります。

::: proposition prop:tstr-finite-model (有限モデルにおける数値)
$|X| = k$ と $m < n$ とします。 $\overline{m}$ と $\overline{n}$ は、$m \ge k - 1$ と $1, \ldots, k$ のそれぞれが $n - m$ を除算する場合にのみ、$X$ を超えるモデル内で同じ値になります。
:::

::: proof
$f : X \to X$ と $x \in X$ とします。シーケンス $x, f(x), f^2(x), \ldots$ は、最大 $k - d \le k - 1$ ステップの後、ある程度の長さのサイクル $d \le k$ に入ります。 $m \ge k - 1$ と $d$ が $n - m$ を割る場合、$f^m(x)$ がサイクル上にあり、$f^n(x) = f^{n-m}(f^m(x)) = f^m(x)$ になります。つまり、$f$ごとに$f^m = f^n$になります。

逆に$X = \{0, \ldots, k - 1\}$とします。 $m < k - 1$ の場合は、$f(x) = \min(x + 1, k - 1)$ を選択してください。次に$f^m(0) = m$と$f^n(0) = \min(n, k - 1) \ne m$。一部の $d \le k$ が $n - m$ を分割しない場合は、$0, 1, \ldots, d - 1$ をサイクルで移動し、他の点を固定する $f$ を選択します。続いて$f^m(0) \ne f^n(0)$。
:::

::: lean prop:tstr-finite-model
:::

$k = 3$ では、ルールは $\overline{2}$ と $\overline{4}$ をサイクル $0 \mapsto 1 \mapsto 2 \mapsto 0$ で分離します。無限集合にわたって、モデルはすべての数字を分離します (@exr:tstr-infinite-faithful)。

::: check chk:tstr-set-model
1. $[\![\mathrm{Prop}]\!] = \{\emptyset, \{\emptyset\}\}$ がモデル内の命題のすべての証明を同等にするのはなぜですか?
2. @prop:tstr-finite-model では、$\overline{0}$ と $\overline{n}$ が 1 つの要素のセットに対して同じ値を持つような最小の $n > 0$ はどれですか?
:::
