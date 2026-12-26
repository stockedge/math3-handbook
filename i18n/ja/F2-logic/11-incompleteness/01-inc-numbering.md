---
title: ゲーデル番号付け
---

$\mathcal{L}_A$ の式は有限の記号列であり、導出は有限の式のツリーです。算術でそれらについて語らせるために、それぞれに番号を与え、そこから読み取れるようにします。このプロパティを使用したあらゆるコーディングが可能です。素因数分解が一意であることが F1 によって証明されたため (@thm:fundamental-theorem-arithmetic)、素数の累乗によるコーディングを使用します。

## シーケンスのコード

$p_1 = 2$、$p_2 = 3$、$p_3 = 5$ とし、一般に $p_i$ を $i$ 番目の素数とします。

::: definition def:inc-godel-number (ゲーデル数)
1. 自然数の有限数列 $(a_1, \dots, a_k)$ の *コード* は次のとおりです。
$$ \langle a_1, \dots, a_k \rangle = p_1^{a_1 + 1} \, p_2^{a_2 + 1} \cdots p_k^{a_k + 1} , $$
空のシーケンスのコードは $\langle \rangle = 1$ です。
2. $\mathcal{L}_A$ の公式文字列の各シンボル $s$ は、以下の表の番号 $\# s$ を取得します。変数 $v_i$ は $\# v_i = 17 + i$ を取得します。
3. シンボルの文字列 $s_1 s_2 \cdots s_k$ の **ゲーデル数** は $\ulcorner s_1 \cdots s_k \urcorner = \langle \# s_1, \dots, \# s_k \rangle$ です。特に、各項と各式にはゲーデル数があります。
:::

::: lean def:inc-godel-number
:::

|記号 |番号 |記号 |番号 |記号 |番号 |
|---|---|---|---|---|---|
| $\bot$ | $1$ | | | | $12$ |
| $\neg$ | $2$ | | | | $13$ |
| $\wedge$ | $3$ | | | | $14$ |
| $\vee$ | $4$ | | | | $15$ |
| $\to$ | $5$ | | | | $16$ |
| $\leftrightarrow$ | $6$ | | | | |

シンボルへの番号の割り当て、およびそれを介した式への番号の割り当ては、**ゲーデル番号付け**と呼ばれます。指数は $a_i$ ではなく $a_i + 1$ であるため、エントリ $0$ はコード内に素数を残します。その後、シーケンスの長さをコードから読み取ることができます。

::: example ex:inc-codes (いくつかのゲーデル数)
1. 式 $\bot$ には番号 $\langle 1 \rangle = 2^2 = 4$ があり、$\neg \bot$ には番号 $\langle 2, 1 \rangle = 2^3 \cdot 3^2 = 72$ があります。
2. 式 $0 = 0$ は正式な文字列 $= 0 \, 0$ です。その番号は$\langle 9, 12, 12 \rangle = 2^{10} \cdot 3^{13} \cdot 5^{13} = 1\,992\,903\,750\,000\,000\,000$です。
3. $v_0$の場合は$x$と書きます。式 $\neg (S(x) = 0)$ は正式な文字列 $\neg = S v_0 \, 0$ であるため、その番号は $\langle 2, 9, 13, 17, 12 \rangle = 2^3 \cdot 3^{10} \cdot 5^{14} \cdot 7^{18} \cdot 11^{13}$、つまり $45$ 桁の番号になります。 @fig:inc-coding は計算を示します。
:::

::: figure fig:inc-coding {fig=f2-inc-coding width=0.95}
$\neg (S(x) = 0)$のゲーデル数。公式の文字列には 5 つの記号があります。各記号を数表で調べ、$i$ 番目の数 $a_i$ が $i$ 番目の素数の指数 $a_i + 1$ となり、その積がゲーデル数となります。
:::

数は多いですが、その大きさは問題ではありません。小さな例を超えて手動で計算することはありません。重要なのは、何をコード化するかを決定することです。

::: proposition prop:inc-coding-injective (コーディングは単射的です)
1. $\langle a_1, \dots, a_k \rangle = \langle b_1, \dots, b_m \rangle$ の場合、$i$ ごとに $k = m$ と $a_i = b_i$。
2. 数値 $n$ は、$n \geq 1$ と $p_1, \dots, p_k$ のそれぞれが $n$ を除算する場合に限り、シーケンスのコードになります。ここで、$p_k$ は、$n$ を除算する最大の素数です。
3. 弦が異なればゲーデル数も異なります。特に、公式が異なれば、ゲーデル数も異なります。
:::

::: proof
1. 素数 $p_i$ は、$i \leq k$ については $\langle a_1, \dots, a_k \rangle$ を正確に $a_i + 1$ 倍で割りますが、$i > k$ についてはまったく分割しません。独自の因数分解により、2 つのコードは同じ指数を持つ同じ素数を持ちます。したがって、コードを分割する素数の数である $k$ は、$m$ および $a_i + 1 = b_i + 1$ に等しくなります。
2. コードは $p_1, \dots, p_k$ で区切られた形で記載されています。逆に、$n$ がこの形式の場合、$p_i$ を $n$ で割った回数を $e_i \geq 1$ とします。続いて$n = \langle e_1 - 1, \dots, e_k - 1 \rangle$。 $n = 1$ の場合、素数のリストは空であり、$n$ は空のシーケンスをコード化します。
3. 表内のシンボルが異なれば、番号も異なります。同じゲーデル数を持つ 2 つの弦は、パート 1 による記号番号の順序が同じであるため、同じ文字列になります。数式は文字列 (@def:fol-formula) です。
:::

::: lean prop:inc-coding-injective
:::

パート 2 では、$n$ を $2, 3, 5, \dots$ で順番に割り、各素数が何回割るかを数え、商が $1$ になったときに停止するという手順を示します。 $100 = 2^2 \cdot 5^2$ という数字はコードではありません。$5$ はそれを除算しますが、$3$ は除算しないからです。数値 $108 = 2^2 \cdot 3^3$ は、文字列 $\bot \neg$ であるシーケンス $(1, 2)$ をコード化します。この文字列は数式ではないため、$108$ は数式のゲーデル数ではありません。

## エンコードとデコード

パッケージexamples/F2/godelは、第5章のパッケージexamples/F2/folの数式をコーディングします。$v_0, \dots, v_4$には$x, y, z, u, w$を、他の変数にはv5、v6などを書き込みます。

::: algorithm alg:inc-encode (式のゲーデル数)
入力: $\mathcal{L}_A$ の式 $\varphi$。出力: $\ulcorner \varphi \urcorner$。

1. 公式文字列として $\varphi$ を書き込みます。用語と原子式はポーランド語形式で、括弧はバイナリ接続詞のみを囲みます。
2. 各シンボル $s$ をその番号 $\# s$ に置き換えて、$a_1, \dots, a_k$ を取得します。
3. 任意のサイズの数値で計算された $p_1^{a_1 + 1} \cdots p_k^{a_k + 1}$ を返します。
:::

```go file=examples/F2/godel/godel.go region=encode

// Encode is the Gödel number of f: the code of the sequence of the codes of the symbols of its official string.
func Encode(f *fol.Formula) (*big.Int, error) {
    syms, err := Symbols(f)
    if err != nil {
        return nil, err
    }
    codes := make([]int64, len(syms))
    for i, s := range syms {
        if c, ok := Code[s]; ok {
            codes[i] = c
        } else {
            v, _ := strconv.ParseInt(s[1:], 10, 64) // s is v0, v1, ...
            codes[i] = VarBase + v
        }
    }
    return Seq(codes), nil
}
```

::: algorithm alg:inc-decode (数値の公式)
入力: 数値 $n$。出力: $\varphi$ と $\ulcorner \varphi \urcorner = n$ の式、または何も存在しないという答え。

1. @prop:inc-coding-injective のパート 2 と同様に、$n$ を $p_1, p_2, \dots$ で順番に除算します。 $n$ がコードでない場合は、「なし」で停止します
2. 指数 $e_1, \dots, e_k$ を数字 $e_1 - 1, \dots, e_k - 1$ のシンボルに変換します。数字に記号がない場合は、「なし」で終了します
3. 文字列から左から右に数式を読み取ります。@prop:fol-formula-readability の証明のように、最初の記号が形式を固定します。読み取りに失敗した場合、またはシンボルが残った場合は、「なし」で停止します。
:::

ステップ 3 に戻る必要はありません。 $=$ または $<$ で始まる式の後に 2 つの項が続き、$\neg$ の後に式が続きます。量化子の後には変数と式が続き、$($ には式、接続詞、式、および $)$ が続きます。 $S$ で始まる用語の後には 1 つの用語が続き、$+$ または $\cdot$ の場合は 2 つの用語が続きます。リストはこのリーダーに与えられます。

```go file=examples/F2/godel/godel.go region=decode

// term reads a term in Polish form: a variable, 0, S t, + t u or · t u.
func (r *reader) term() (*fol.Term, error) {
    s, isVar, err := r.next()
    if err != nil {
        return nil, err
    }
    n, ok := Lang.Funcs[s]
    if isVar {
        return fol.V(s), nil
    } else if !ok {
        return nil, fmt.Errorf("godel: a term cannot start with %s", s)
    }
    args := make([]*fol.Term, n)
    for i := range args {
        if args[i], err = r.term(); err != nil {
            return nil, err
        }
    }
    return fol.F(s, args...), nil
}

// formula reads a formula: ⊥, = t u, < t u, ¬φ, (φ ∘ ψ), ∀v φ or ∃v φ. The first symbol fixes the form, so the
// reader never goes back.
func (r *reader) formula() (*fol.Formula, error) {
    s, isVar, err := r.next()
    if err != nil {
        return nil, err
    }
    switch {
    case isVar:
        return nil, fmt.Errorf("godel: a formula cannot start with the variable %s", s)
    case s == "⊥":
        return fol.Falsum(), nil
    case s == "=" || s == "<":
        t, err := r.term()
        if err != nil {
            return nil, err
        }
        u, err := r.term()
        if err != nil {
            return nil, err
        }
        if s == "=" {
            return fol.Equals(t, u), nil
        }
        return fol.R("<", t, u), nil
    case s == "¬":
        a, err := r.formula()
        if err != nil {
            return nil, err
        }
        return fol.Neg(a), nil
    case s == "∀" || s == "∃":
        x, isVar, err := r.next()
        if err != nil || !isVar {
            return nil, fmt.Errorf("godel: a quantifier must be followed by a variable")
        }
        a, err := r.formula()
        if err != nil {
            return nil, err
        }
        if s == "∀" {
            return fol.Forall(x, a), nil
        }
        return fol.Exists(x, a), nil
    case s == "(":
        a, err := r.formula()
        if err != nil {
            return nil, err
        }
        c, _, err := r.next()
        k, ok := map[string]fol.Kind{"∧": fol.And, "∨": fol.Or, "→": fol.Imp, "↔": fol.Iff}[c]
        if err != nil || !ok {
            return nil, fmt.Errorf("godel: a binary connective is missing")
        }
        b, err := r.formula()
        if err != nil {
            return nil, err
        }
        if c, _, err := r.next(); err != nil || c != ")" {
            return nil, fmt.Errorf("godel: a closing parenthesis is missing")
        }
        return fol.Binary(k, a, b), nil
    }
    return nil, fmt.Errorf("godel: a formula cannot start with %s", s)
}
```

このテストでは、第 5 章の算術の各公式と $\mathsf{Q}$ の各公理の番号を解読し、結果がその公式であることを確認します。また、@ex:inc-codes の番号もチェックされ、$100$ と $108$ が拒否されることも確認されます。

## 導出コード

派生はツリーです。そのルートには結論が含まれ、葉には仮定が含まれ、他の各ノードはルールのステップです。第 3 章と第 6 章のルールに固定順序で $1, 2, \dots, r$ と番号を付け、仮定リーフに $0$ という番号を付けます。派生 $D$ のコードは、ツリー上の再帰によって定義されます。

- $D$ がラベル $n$ を持つ仮定 $\varphi$ の場合、$\ulcorner D \urcorner = \langle 0, n, \ulcorner \varphi \urcorner \rangle$。
- $D$ が、ラベル $n$ (ルールが何も放電しない場合は $n = 0$)、結論 $\varphi$ および前提 $D_1, \dots, D_m$ を持つ、番号 $j$ のルールのステップで終了する場合、$\ulcorner D \urcorner = \langle j, n, \ulcorner \varphi \urcorner, \ulcorner D_1 \urcorner, \dots, \ulcorner D_m \urcorner \rangle$ になります。

したがって、派生のコードはコードのコードです。 @prop:inc-coding-injective のパート 1 とツリー上の帰納により、コードは導出を決定します。コードの各エントリはコードよりも小さいため、構内のコードは $\ulcorner D \urcorner$ よりも小さくなります。

::: proposition prop:inc-derivation-check (導出を数値で確認する)
$T$ を $\mathcal{L}_A$ の文のセットとし、プログラムが数値ごとに、$T$ の文のゲーデル数であるかどうかを決定します。次に、プログラムは、数値のペア $(n, m)$ ごとに、$n$ が、結論がゲーデル数 $m$ であり、その公開仮定がすべて $T$ にある導出のコードであるかどうかを決定します。このプログラムの各ループは、ループが開始される前に、$n$ と $m$ から計算される境界を下回る数値にわたって実行されます。
:::

::: proof
プログラムは、$n$ までの素数による試算除算によって、@alg:inc-decode と同様に $n$ を因数分解します。ルール番号、ラベル、結論の番号を読み取り、結論を解読します。再帰によってプレミスのエントリを同様に処理し、これらのエントリは $n$ よりも小さくなります。各ステップが成功すると、ツリーが作成されます。これは、ツリー上で第 6 章 (@alg:fnd-eigenvariable) のチェッカーを実行し、制限された回数だけ各ノードを訪問します。最後に、$T$ のプログラムでそれぞれの開いた仮定をテストし、その結論の数値を $m$ と比較します。この説明の各検索は、$n$ または $m$ 未満の番号、または $n$ よりも小さいツリーのノードに対して実行されます。
:::

@sec:inc-representable では命題の最後の文が重要です。すべてのループの境界が事前に固定されているプログラムは、永久に実行することはできません。 $T$ のプログラムには、ステートメントが記述されたとおりに保持されるように、同じプロパティが必要です。 $T = \mathsf{Q}$ の場合、テストは 8 つの数値との比較です。 $T = \mathsf{PA}$ の場合、文が帰納公理 $\mathrm{I}_\varphi$ であるかどうかもテストされ、これは文字列の形状のチェックです。

::: check chk:inc-numbering
1. 式 $\neg \neg \bot$ および $0 < 0$ のゲーデル数を素数べき乗の積として計算します。
2. $2^3 \cdot 3^2 \cdot 7^2$はシーケンスのコードですか? $2 \cdot 3 \cdot 5$ですか？
3. @prop:inc-derivation-check には、$T$ をリストするプログラムだけでなく、$T$ のメンバーシップを決定するプログラムが必要なのはなぜですか?
:::
